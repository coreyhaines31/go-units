package units

import (
	"math/big"
	"slices"
	"strings"
)

// Lookup finds the unit input names.
//
// Spaces, underscores and runs of hyphens count as one hyphen and dots are
// ignored, so "fl oz", "fl_oz" and "fl. oz." are the same spelling. A symbol
// listed in Unit.Symbols matches with its exact case (MB is a megabyte, Mb a
// megabit, mm a millimetre); every name in Unit.Names matches ignoring ASCII
// case ("Kilometres").
//
// Lookup fails with *AmbiguousUnitError for a bare gal, qt, pt, cup or fl oz,
// which differ between US customary and imperial, for a bare ton, and for a
// case-sensitive symbol written with the wrong case. It fails with
// *UnknownUnitError for any other spelling it does not know.
func Lookup(input string) (Unit, error) {
	spelled := normalizeSpelling(input)
	if spelled == "" {
		return Unit{}, &UnknownUnitError{Input: input}
	}
	folded := asciiLower(spelled)
	for _, u := range table {
		if u.ID == spelled || slices.Contains(u.Symbols, spelled) {
			return u.clone(), nil
		}
	}
	for _, u := range table {
		if slices.Contains(u.Names, folded) {
			return u.clone(), nil
		}
	}
	choices := ambiguousChoices(folded)
	if len(choices) == 0 {
		for _, u := range table {
			for _, s := range u.Symbols {
				if asciiLower(s) == folded && !slices.Contains(choices, s) {
					choices = append(choices, s)
				}
			}
		}
	}
	if len(choices) > 0 {
		return Unit{}, &AmbiguousUnitError{Input: input, Choices: choices}
	}
	return Unit{}, &UnknownUnitError{Input: input}
}

// normalizeSpelling trims s, drops dots, and turns each run of spaces,
// underscores, hyphens and tabs into one hyphen. Every separator is ASCII, so
// it works on bytes and leaves other text unchanged.
func normalizeSpelling(s string) string {
	var b strings.Builder
	pending := false
	for _, c := range []byte(trimSpace(s)) {
		switch c {
		case '.':
			continue
		case ' ', '_', '-', '\t':
			pending = b.Len() > 0
			continue
		}
		if pending {
			b.WriteByte('-')
		}
		pending = false
		b.WriteByte(c)
	}
	return b.String()
}

// MaxNumberLen is the longest number text, in bytes, that ParseValue accepts.
const MaxNumberLen = 64

// MaxExponent is the largest decimal exponent magnitude ParseValue accepts, as
// in 1e30.
const MaxExponent = 30

// ParseValue parses a number exactly: an integer ("-40"), a decimal ("98.6",
// ".5", "5."), scientific notation ("1.5e3", with an exponent of at most
// MaxExponent), or a fraction ("1/3"). A leading + or - is allowed; spaces,
// digit separators, nan and inf are not. It fails with *InvalidNumberError.
func ParseValue(s string) (*big.Rat, error) {
	if len(s) == 0 || len(s) > MaxNumberLen || !numberShapeOK(s) {
		return nil, &InvalidNumberError{Input: s}
	}
	r, ok := parseRational(s)
	if !ok {
		return nil, &InvalidNumberError{Input: s}
	}
	return r, nil
}

// numberShapeOK checks the characters and the exponent size before s reaches
// the exact parser. Exponents with more than three digits are refused.
func numberShapeOK(s string) bool {
	expDigits, expValue := 0, 0
	inExp := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == 'e' || c == 'E':
			inExp = true
		case isDigit(c):
			if inExp {
				expDigits++
				if expDigits > 3 {
					return false
				}
				expValue = expValue*10 + int(c-'0')
			}
		case c == '.' || c == '+' || c == '-' || c == '/':
		default:
			return false
		}
	}
	return expValue <= MaxExponent
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

// digitsEnd returns the index of the first non-digit in s at or after i.
func digitsEnd(s string, i int) int {
	for i < len(s) && isDigit(s[i]) {
		i++
	}
	return i
}

// parseRational parses the grammar
//
//	integer:  [+-]?[0-9]+
//	fraction: [+-]?[0-9]+/[0-9]+          (a zero denominator fails)
//	decimal:  [+-]?([0-9]+(.[0-9]*)?|.[0-9]+)([eE][+-]?[0-9]+)?
//
// into an exact value.
func parseRational(s string) (*big.Rat, bool) {
	i := 0
	neg := false
	if s[0] == '+' || s[0] == '-' {
		neg = s[0] == '-'
		i = 1
	}
	intStart := i
	intEnd := digitsEnd(s, i)
	intDigits := s[intStart:intEnd]
	i = intEnd

	// A fraction.
	if i < len(s) && s[i] == '/' {
		denDigits := s[i+1:]
		if intDigits == "" || denDigits == "" || digitsEnd(denDigits, 0) != len(denDigits) {
			return nil, false
		}
		num, _ := new(big.Int).SetString(intDigits, 10)
		den, _ := new(big.Int).SetString(denDigits, 10)
		if den.Sign() == 0 {
			return nil, false
		}
		if neg {
			num.Neg(num)
		}
		return new(big.Rat).SetFrac(num, den), true
	}

	// An integer or a decimal, with an optional exponent.
	fracDigits := ""
	if i < len(s) && s[i] == '.' {
		end := digitsEnd(s, i+1)
		fracDigits = s[i+1 : end]
		i = end
	}
	if intDigits == "" && fracDigits == "" {
		return nil, false
	}
	exp := 0
	if i < len(s) {
		if s[i] != 'e' && s[i] != 'E' {
			return nil, false
		}
		i++
		expNeg := false
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			expNeg = s[i] == '-'
			i++
		}
		end := digitsEnd(s, i)
		if end == i || end != len(s) {
			return nil, false
		}
		for _, c := range []byte(s[i:end]) {
			exp = exp*10 + int(c-'0')
		}
		if expNeg {
			exp = -exp
		}
	}
	mantissa, _ := new(big.Int).SetString(intDigits+fracDigits, 10)
	if neg {
		mantissa.Neg(mantissa)
	}
	exp -= len(fracDigits)
	r := new(big.Rat).SetInt(mantissa)
	if exp != 0 {
		p := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(abs(exp))), nil)
		if exp > 0 {
			r.Mul(r, new(big.Rat).SetInt(p))
		} else {
			r.Quo(r, new(big.Rat).SetInt(p))
		}
	}
	return r, true
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// ConvertUnits converts value from unit from to unit to, exactly. It fails
// with *DimensionMismatchError when the units measure different dimensions.
func ConvertUnits(value *big.Rat, from, to Unit) (*big.Rat, error) {
	if from.Dimension != to.Dimension {
		return nil, &DimensionMismatchError{From: from.ID, To: to.ID, FromDimension: from.Dimension, ToDimension: to.Dimension}
	}
	base := new(big.Rat).Mul(value, from.Factor())
	base.Add(base, from.Offset())
	base.Sub(base, to.Offset())
	return base.Quo(base, to.Factor()), nil
}

// Convert converts value between two unit spellings, such as
// Convert(v, "km", "mi"). It fails with the errors of Lookup and ConvertUnits.
func Convert(value *big.Rat, from, to string) (*big.Rat, error) {
	a, err := Lookup(from)
	if err != nil {
		return nil, err
	}
	b, err := Lookup(to)
	if err != nil {
		return nil, err
	}
	return ConvertUnits(value, a, b)
}

// ConvertText parses value and converts it, as in ConvertText("98.6", "F", "C").
// It fails with the errors of ParseValue and Convert.
func ConvertText(value, from, to string) (*big.Rat, error) {
	v, err := ParseValue(value)
	if err != nil {
		return nil, err
	}
	return Convert(v, from, to)
}

// Ladder returns the units BestUnit chooses between for u, from small to large,
// or nil when u has no family. A byte joins the binary ladder (B, KiB, MiB, ...);
// write kB or larger to stay with powers of 1000.
func Ladder(u Unit) []Unit {
	family := u.Family
	if family == "bytes" {
		family = "bytes-iec"
	}
	if family == "" {
		return nil
	}
	var out []Unit
	for _, c := range table {
		if c.Family == family || (c.Family == "bytes" && (family == "bytes-iec" || family == "bytes-si")) {
			out = append(out, c.clone())
		}
	}
	return out
}

// BestUnit picks the unit that shows value (measured in u) most readably: the
// largest unit on u's ladder in which the value is at least 1, or the smallest
// when none is. It returns u itself for zero and for units without a ladder,
// such as temperatures. BestUnit(1536, MiB) is GiB; BestUnit(1500, m) is km.
func BestUnit(value *big.Rat, u Unit) Unit {
	steps := Ladder(u)
	if len(steps) == 0 || value.Sign() == 0 {
		return u.clone()
	}
	size := new(big.Rat).Abs(value)
	one := big.NewRat(1, 1)
	pick := 0
	for i, step := range steps {
		there, err := ConvertUnits(size, u, step)
		if err == nil && there.Cmp(one) >= 0 {
			pick = i
		}
	}
	return steps[pick]
}
