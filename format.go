package units

import (
	"fmt"
	"math/big"
	"strings"
)

// MaxDecimals is the most digits after the decimal point the formatters print.
const MaxDecimals = 30

func checkDecimals(n int) {
	if n < 0 || n > MaxDecimals {
		panic(fmt.Sprintf("units: decimals %d out of range 0 to %d", n, MaxDecimals))
	}
}

// FormatNumber returns x with exactly decimals digits after the point,
// rounding halves away from zero (2.5 to 3, -2.5 to -3). A value that rounds
// to zero prints without a sign. It panics unless 0 <= decimals <= MaxDecimals.
func FormatNumber(x *big.Rat, decimals int) string {
	checkDecimals(decimals)
	s := x.FloatString(decimals)
	if strings.HasPrefix(s, "-") && strings.Trim(s, "-.0") == "" {
		return s[1:]
	}
	return s
}

// FormatNumberTrimmed returns x rounded to at most maxDecimals digits after the
// point, without trailing zeros: 1.5 with 6 is "1.5" and 2 is "2". It panics
// unless 0 <= maxDecimals <= MaxDecimals.
func FormatNumberTrimmed(x *big.Rat, maxDecimals int) string {
	s := FormatNumber(x, maxDecimals)
	if !strings.Contains(s, ".") {
		return s
	}
	return strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
}

// Format returns x with exactly decimals digits and u's symbol: 1.5 in GiB with
// 2 decimals is "1.50 GiB".
func Format(x *big.Rat, u Unit, decimals int) string {
	return FormatNumber(x, decimals) + " " + u.Symbol
}

// FormatTrimmed returns x with at most maxDecimals digits and u's symbol: 37 in
// C with 2 is "37 °C".
func FormatTrimmed(x *big.Rat, u Unit, maxDecimals int) string {
	return FormatNumberTrimmed(x, maxDecimals) + " " + u.Symbol
}

// FormatBest converts x (measured in u) to BestUnit and formats it with at most
// maxDecimals digits: 1536 MiB with 2 is "1.5 GiB".
func FormatBest(x *big.Rat, u Unit, maxDecimals int) string {
	target := BestUnit(x, u)
	shown, err := ConvertUnits(x, u, target)
	if err != nil {
		shown = x
	}
	return FormatTrimmed(shown, target, maxDecimals)
}
