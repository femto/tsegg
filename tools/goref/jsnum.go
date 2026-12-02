// What test/jsnum.egg must print, from the Go code it ports.
package main

import (
	"fmt"

	"github.com/microsoft/TypeScript/tsc/internal/jsnum"
)

func main() {
	inputs := []string{
		"", "   ", "\t\n\r\u2028\u2029\uFEFF\u300042\u00A0", "\u008542", "\u200B42",
		"0", "-0", "+0", "000", "007", "42", "-42", "+42",
		"9007199254740991", "-9007199254740991", "9007199254740992", "9007199254740993",
		"0.1", "0.2", "0.30000000000000004", ".5", "5.", "-.5", "+5.", "0.000001", "0.0000001",
		"1e-6", "1e-7", "1e20", "1e21", "1e+21", "1e23", "1.5e+20", "1.5e+21",
		"1.7976931348623157e+308", "5e-324", "1e309", "-1e309", "1e-400", "-1e-400",
		"Infinity", "+Infinity", "-Infinity", "NaN",
		"0b0", "0b1010", "0B11111111", "0b10000000000000000000000000000000000000000000000000000000000000000",
		"0o0", "0o755", "0O77777777777777777777777",
		"0x0", "0xFF", "0X1fffffffffffff", "0x100000000000000000000",
		"0b2", "0o8", "0xG", "0x", "-0x1", "+0x1", ".", "1e", "1e+", "1e-", "1.2.3", "1_0", "abc",
	}
	for _, s := range inputs {
		n := jsnum.FromString(s)
		fmt.Printf("from %q -> %s\n", s, n.String())
	}

	bigs := []string{
		"0n", "000n", "42n", "00042n", "123456789012345678901234567890n",
		"0b0n", "0b101010n", "0B111111111111111111111111111111111111111111111111111111111111111111111111n",
		"0o0n", "0o755n", "0O777777777777777777777777777777n",
		"0x0n", "0xdeadbeefn", "0Xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffn",
	}
	for _, s := range bigs {
		fmt.Printf("pbi %s -> %s\n", s, jsnum.ParsePseudoBigInt(s))
	}

	p0 := jsnum.ParseValidBigInt("0n")
	pm0 := jsnum.ParseValidBigInt("-0n")
	p1 := jsnum.ParseValidBigInt("42n")
	pm1 := jsnum.ParseValidBigInt("-42n")
	p2 := jsnum.ParseValidBigInt("100n")
	pm2 := jsnum.ParseValidBigInt("-100n")
	fmt.Printf("pbi_str: %s %s %s %s\n", p0.String(), pm0.String(), p1.String(), pm1.String())
	fmt.Printf("pbi_cmp: %d %d %d %d %d %d\n",
		p0.Compare(pm0), p1.Compare(p2), p2.Compare(p1),
		pm1.Compare(pm2), pm1.Compare(p1), p0.Compare(pm1),
	)

	a := jsnum.Number(4294967297.5) // 2^32 + 1.5 -> int32 = 1
	b := jsnum.Number(-1)
	c := jsnum.Number(3)
	fmt.Printf("bit: %s %s %s %s %s %s %s\n",
		b.UnsignedRightShift(jsnum.Number(0)).String(),
		b.SignedRightShift(jsnum.Number(1)).String(),
		a.LeftShift(c).String(),
		jsnum.Number(0).BitwiseNOT().String(),
		jsnum.Number(0xF0).BitwiseOR(jsnum.Number(0x0F)).String(),
		jsnum.Number(0xF0).BitwiseAND(jsnum.Number(0x3C)).String(),
		jsnum.Number(0xF0).BitwiseXOR(jsnum.Number(0x3C)).String(),
	)
	fmt.Printf("math: %s %s %s %s %s %s\n",
		jsnum.Number(-1.2).Floor().String(),
		jsnum.Number(1.9).Floor().String(),
		jsnum.Number(-3.5).Abs().String(),
		jsnum.Number(5.5).Remainder(jsnum.Number(2)).String(),
		jsnum.Number(-5.5).Remainder(jsnum.Number(2)).String(),
		jsnum.Number(5).Remainder(jsnum.Number(0)).String(),
	)
}
