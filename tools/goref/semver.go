// What test/semver.egg must print, from the Go code it ports:
// TryParseVersion, Version.Compare, TryParseVersionRange, VersionRange.String,
// and VersionRange.Test across valid/invalid versions and range grammars.
package main

import (
	"fmt"

	"github.com/microsoft/TypeScript/tsc/internal/semver"
)

func main() {
	fmt.Println("=== TryParseVersion")
	parseInputs := []string{
		"1",
		"1.2",
		"1.2.3",
		"0.0.0-0",
		"1.2.3-alpha.1",
		"1.2.3-0.3.7",
		"1.2.3+build.123",
		"1.2.3-beta.11+exp.sha.5114f85",
		"1.2.3-x-y-z.--",
		"1.2.3-\u212A",
		"1.2.3+\u017F",
		"",
		"01.2.3",
		"1.02.3",
		"1.2.03",
		"1.2.3-",
		"1.2.3+",
		"1.2.3-01",
		"1.2.3-a..b",
		"1.2.3+a..b",
		"99999999999.0.0",
		"1.2.3.4",
		"v1.2.3",
	}
	for _, s := range parseInputs {
		v, err := semver.TryParseVersion(s)
		if err != nil {
			fmt.Printf("  \"%s\" -> err\n", s)
		} else {
			fmt.Printf("  \"%s\" -> %s\n", s, v.String())
		}
	}

	fmt.Println("=== Version.Compare")
	cmpPairs := [][2]string{
		{"1.0.0", "1.0.0"},
		{"1.0.0+a", "1.0.0+b"},
		{"1.0.0-alpha", "1.0.0"},
		{"1.0.0-alpha", "1.0.0-alpha.1"},
		{"1.0.0-alpha.1", "1.0.0-alpha.beta"},
		{"1.0.0-alpha.beta", "1.0.0-beta"},
		{"1.0.0-beta", "1.0.0-beta.2"},
		{"1.0.0-beta.2", "1.0.0-beta.11"},
		{"1.0.0-beta.11", "1.0.0-rc.1"},
		{"1.0.0-rc.1", "1.0.0"},
		{"1.0.0-999999999999", "1.0.0-1000000000000"},
		{"1.0.0-999999999999", "1.0.0-999999999998"},
		{"2.0.0", "1.9.9"},
	}
	for _, pair := range cmpPairs {
		a := semver.MustParse(pair[0])
		b := semver.MustParse(pair[1])
		fmt.Printf("  cmp(%s, %s) = %d\n", pair[0], pair[1], a.Compare(&b))
	}

	fmt.Println("=== TryParseVersionRange & Test")
	rangeInputs := []string{
		"*",
		"",
		"x",
		"1.x",
		"1.2.x",
		"=1.2.3",
		"<1.2.3",
		"<=1.2.3",
		">1.2.3",
		">=1.2.3",
		"<1.2",
		"<=1.2",
		">1.2",
		">=1.2",
		"<*",
		">*",
		"~1",
		"~1.2",
		"~1.2.3",
		"^0.0.3",
		"^0.2.3",
		"^1.2.3",
		"^0.x",
		"^0.0.x",
		"1.2.3 - 2.3.4",
		"1.2 - 2.3.4",
		"1.2.3 - 2.3",
		"1.2.3 - 2",
		"* - 2.0.0",
		"1.0.0 - *",
		">=1.0.0 <2.0.0 || >=3.0.0",
		"|| 1.2.3 ||",
		">= 1.2.3",
		"1.2.3 -",
		"foo",
		"1.2.3 - 2.3.4 - 3.4.5",
		"\u00A01.2.3",
		"1.2.3\v<2.0.0",
		"1.2.3-\u212A",
		"^4294967295.0.0",
	}
	testVers := []semver.Version{
		semver.MustParse("0.0.3"),
		semver.MustParse("0.2.5"),
		semver.MustParse("1.2.0-0"),
		semver.MustParse("1.2.3"),
		semver.MustParse("1.5.0"),
		semver.MustParse("2.3.4"),
		semver.MustParse("3.1.0"),
	}
	for _, s := range rangeInputs {
		vr, ok := semver.TryParseVersionRange(s)
		if !ok {
			fmt.Printf("  \"%s\" -> invalid\n", s)
			continue
		}
		mask := make([]byte, len(testVers))
		for i := range testVers {
			if vr.Test(&testVers[i]) {
				mask[i] = '1'
			} else {
				mask[i] = '0'
			}
		}
		fmt.Printf("  \"%s\" -> \"%s\" mask=%s\n", s, vr.String(), string(mask))
	}
}
