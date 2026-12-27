// Command units converts values, lists units and describes one unit.
package main

import (
	"errors"
	"math/big"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	units "github.com/coreyhaines31/go-units"
)

const version = "0.1.0"

// usage is printed as is, without a trailing newline, as the Blood version does.
const usage = `units: convert and format length, mass, volume, temperature and data sizes

Usage:
  units convert <value> <from> [<to> | auto] [--decimals N] [--json]
  units list [length | mass | volume | temperature | data] [--json]
  units info <unit> [--json]
  units --help | --version

Commands:
  convert   Convert a value. With no <to>, or with "auto", pick a readable unit
            from the same family (1536 MiB shows as 1.5 GiB).
  list      List supported units with their ids, symbols, names and factors.
  info      Show one unit and every spelling it accepts.

Options:
  -d, --decimals N   Print exactly N digits after the point (0 to 30). Without it,
                     results are rounded to 6 digits and trailing zeros removed.
  --json             Print JSON on standard output, errors included.
  -h, --help         Print this help.
  -V, --version      Print the version.

Examples:
  units convert 10 km mi
  units convert 98.6 F C
  units convert 1 imp-gal l
  units convert 1536 MiB GiB
  units convert 1536 MiB
  units convert 2 "us fl oz" ml --decimals 2
  units list length --json

Volume units that differ between US customary and imperial need a prefix:
us-gal or imp-gal, us-pt or imp-pt, and so on. Quote spellings with spaces.

Exit status: 0 on success, 1 for bad input (an invalid number, an unknown or
ambiguous unit, or units of different dimensions), 2 for a usage error.`

// outcome is what one run prints and its exit status.
type outcome struct {
	code     int
	out, err string
}

// args is the parsed command line.
type args struct {
	positionals []string
	json        bool
	help        bool
	version     bool
	decimals    int // -1 when --decimals was not given
	problem     string
}

// The flag package stops at the first positional and does not treat -40 as a
// number, so options are parsed by hand: they may appear anywhere.
func parseArgs(list []string) args {
	a := args{decimals: -1}
	setProblem := func(msg string) {
		if a.problem == "" {
			a.problem = msg
		}
	}
	for i := 0; i < len(list); i++ {
		t := list[i]
		switch {
		case t == "--json":
			a.json = true
		case t == "-h" || t == "--help":
			a.help = true
		case t == "-V" || t == "--version":
			a.version = true
		case t == "-d" || t == "--decimals" || strings.HasPrefix(t, "--decimals="):
			value, inline := strings.CutPrefix(t, "--decimals=")
			if !inline {
				value = ""
				if i+1 < len(list) {
					i++
					value = list[i]
				}
			}
			if n, ok := parseDecimals(value); ok {
				a.decimals = n
			} else {
				setProblem("--decimals takes a whole number from 0 to " + strconv.Itoa(units.MaxDecimals))
			}
		case strings.HasPrefix(t, "-") && len(t) > 1 && !looksNumeric(t):
			setProblem("unknown option \"" + t + "\"")
		default:
			a.positionals = append(a.positionals, t)
		}
	}
	return a
}

// parseDecimals accepts ASCII digits with an optional leading +, from 0 to
// units.MaxDecimals.
func parseDecimals(s string) (int, bool) {
	n, err := strconv.ParseUint(strings.TrimPrefix(s, "+"), 10, 64)
	if err != nil || n > units.MaxDecimals {
		return 0, false
	}
	return int(n), true
}

// looksNumeric reports whether t, which starts with -, is a negative number
// such as -40 or -.5 rather than an option.
func looksNumeric(t string) bool {
	return len(t) > 1 && (('0' <= t[1] && t[1] <= '9') || t[1] == '.')
}

// run runs the command line (without the program name) and returns what to print.
func run(list []string) outcome {
	a := parseArgs(list)
	if a.help {
		return outcome{code: 0, out: usage}
	}
	if a.version {
		return outcome{code: 0, out: "units " + version + "\n"}
	}
	if a.problem != "" {
		return usageError(a.problem, a.json)
	}
	if len(a.positionals) == 0 {
		return usageError("missing command", a.json)
	}
	cmd, rest := a.positionals[0], a.positionals[1:]
	switch cmd {
	case "help":
		return outcome{code: 0, out: usage}
	case "convert":
		return convertCmd(rest, a.decimals, a.json)
	case "list":
		return listCmd(rest, a.json)
	case "info":
		return infoCmd(rest, a.json)
	}
	return usageError("unknown command \""+cmd+"\"", a.json)
}

func usageError(msg string, json bool) outcome {
	if json {
		return outcome{code: 2, out: errorJSON("usage", msg)}
	}
	return outcome{code: 2, err: "units: " + msg + "\nRun `units --help` for usage.\n"}
}

// inputError reports bad input with exit status 1.
func inputError(err error, json bool) outcome {
	if json {
		return outcome{code: 1, out: errorJSON(errorCode(err), err.Error())}
	}
	return outcome{code: 1, err: "units: " + err.Error() + "\n"}
}

func errorCode(err error) string {
	var (
		invalid   *units.InvalidNumberError
		unknown   *units.UnknownUnitError
		ambiguous *units.AmbiguousUnitError
		mismatch  *units.DimensionMismatchError
		dimension *units.UnknownDimensionError
	)
	switch {
	case errors.As(err, &invalid):
		return "invalid_number"
	case errors.As(err, &unknown):
		return "unknown_unit"
	case errors.As(err, &ambiguous):
		return "ambiguous_unit"
	case errors.As(err, &mismatch):
		return "dimension_mismatch"
	case errors.As(err, &dimension):
		return "unknown_dimension"
	}
	return "error"
}

func errorJSON(code, msg string) string {
	return `{"error":{"code":` + q(code) + `,"message":` + q(msg) + "}}\n"
}

// q returns s as a quoted JSON string. Unlike encoding/json it leaves <, >, &,
// U+2028 and U+2029 unescaped, matching the Blood version byte for byte.
func q(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if c < 0x20 {
				const hex = "0123456789abcdef"
				b.WriteString(`\u00`)
				b.WriteByte(hex[c>>4])
				b.WriteByte(hex[c&0xf])
			} else {
				b.WriteByte(c)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func qList(xs []string) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = q(x)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func convertCmd(rest []string, decimals int, json bool) outcome {
	if len(rest) < 2 {
		return usageError("convert needs <value> <from> [<to>]", json)
	}
	if len(rest) > 3 {
		return usageError("convert takes <value> <from> [<to>]; quote units with spaces, such as \"fl oz\"", json)
	}
	valueText := rest[0]
	toText := "auto"
	if len(rest) == 3 {
		toText = rest[2]
	}
	value, err := units.ParseValue(valueText)
	if err != nil {
		return inputError(err, json)
	}
	from, err := units.Lookup(rest[1])
	if err != nil {
		return inputError(err, json)
	}
	var to units.Unit
	if strings.EqualFold(toText, "auto") {
		to = units.BestUnit(value, from)
	} else if to, err = units.Lookup(toText); err != nil {
		return inputError(err, json)
	}
	result, err := units.ConvertUnits(value, from, to)
	if err != nil {
		return inputError(err, json)
	}
	var shown string
	if decimals >= 0 {
		shown = units.FormatNumber(result, decimals)
	} else {
		shown = units.FormatNumberTrimmed(result, 6)
	}
	if !json {
		return outcome{code: 0, out: shown + " " + to.Symbol + "\n"}
	}
	out := `{"value":` + q(valueText) +
		`,"from":` + q(from.ID) +
		`,"to":` + q(to.ID) +
		`,"dimension":` + q(from.Dimension.Name()) +
		`,"result":` + shown +
		`,"text":` + q(shown+" "+to.Symbol) +
		`,"exact":` + q(exactText(result)) + "}\n"
	return outcome{code: 0, out: out}
}

// exactText returns x as an exact decimal when it terminates, else as a
// fraction such as 5/9.
func exactText(x *big.Rat) string {
	if x.IsInt() {
		return x.RatString()
	}
	d := new(big.Int).Set(x.Denom())
	twos := int(d.TrailingZeroBits())
	d.Rsh(d, uint(twos))
	fives := 0
	five, m := big.NewInt(5), new(big.Int)
	for {
		q, r := new(big.Int).QuoRem(d, five, m)
		if r.Sign() != 0 {
			break
		}
		d = q
		fives++
	}
	if d.Cmp(big.NewInt(1)) != 0 {
		return x.RatString()
	}
	return x.FloatString(max(twos, fives))
}

// definition says how u relates to its dimension's base unit, such as
// "1 km = 1000 m" or "K = F × 5/9 + 45967/180".
func definition(u units.Unit) string {
	base := u.Dimension.BaseID()
	off := u.Offset()
	if off.Sign() == 0 {
		return "1 " + u.ID + " = " + exactText(u.Factor()) + " " + base
	}
	f := u.Factor()
	if f.Cmp(big.NewRat(1, 1)) == 0 {
		return base + " = " + u.ID + " + " + exactText(off)
	}
	return base + " = " + u.ID + " × " + exactText(f) + " + " + exactText(off)
}

func unitJSON(u units.Unit) string {
	return `{"id":` + q(u.ID) +
		`,"symbol":` + q(u.Symbol) +
		`,"name":` + q(u.Name) +
		`,"dimension":` + q(u.Dimension.Name()) +
		`,"system":` + q(u.System) +
		`,"base":` + q(u.Dimension.BaseID()) +
		`,"factor":` + q(exactText(u.Factor())) +
		`,"offset":` + q(exactText(u.Offset())) +
		`,"symbols":` + qList(u.Symbols) +
		`,"names":` + qList(u.Names) + "}"
}

// pad appends spaces to s until it is width characters wide.
func pad(s string, width int) string {
	if n := utf8.RuneCountInString(s); n < width {
		return s + strings.Repeat(" ", width-n)
	}
	return s
}

func listCmd(rest []string, json bool) outcome {
	if len(rest) > 1 {
		return usageError("list takes at most one dimension", json)
	}
	dims := units.Dimensions()
	if len(rest) == 1 {
		d, err := units.ParseDimension(rest[0])
		if err != nil {
			return inputError(err, json)
		}
		dims = []units.Dimension{d}
	}
	if json {
		var rows []string
		for _, d := range dims {
			for _, u := range units.List(d) {
				rows = append(rows, unitJSON(u))
			}
		}
		return outcome{code: 0, out: "[" + strings.Join(rows, ",") + "]\n"}
	}
	var b strings.Builder
	for _, d := range dims {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(d.Name() + " (base unit: " + d.BaseID() + ")\n")
		for _, u := range units.List(d) {
			b.WriteString("  " + pad(u.ID, 10) + pad(u.Symbol, 11) + pad(u.Name, 22) + definition(u) + "\n")
		}
	}
	return outcome{code: 0, out: b.String()}
}

func infoCmd(rest []string, json bool) outcome {
	if len(rest) != 1 {
		return usageError("info takes one unit; quote units with spaces", json)
	}
	u, err := units.Lookup(rest[0])
	if err != nil {
		return inputError(err, json)
	}
	if json {
		return outcome{code: 0, out: unitJSON(u) + "\n"}
	}
	var spellings []string
	for _, s := range append(append([]string{}, u.Symbols...), u.Names...) {
		if !slices.Contains(spellings, s) {
			spellings = append(spellings, s)
		}
	}
	// Like the usage text, this ends without a trailing newline.
	out := "id:         " + u.ID +
		"\nsymbol:     " + u.Symbol +
		"\nname:       " + u.Name +
		"\ndimension:  " + u.Dimension.Name() +
		"\nsystem:     " + u.System +
		"\ndefinition: " + definition(u) +
		"\nspellings:  " + strings.Join(spellings, ", ")
	return outcome{code: 0, out: out}
}

// validUTF8 replaces each invalid sequence in s with U+FFFD, one per maximal
// subpart of an ill-formed sequence as the Unicode standard recommends, so
// arguments echo in messages the way the Blood version shows them.
func validUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r != utf8.RuneError || size > 1 {
			b.WriteString(s[i : i+size])
			i += size
			continue
		}
		b.WriteRune(utf8.RuneError)
		i += maximalSubpart(s[i:])
	}
	return b.String()
}

// maximalSubpart returns how many bytes of the ill-formed sequence at the start
// of s form a prefix of some valid sequence (at least 1).
func maximalSubpart(s string) int {
	c := s[0]
	var need int
	lo, hi := byte(0x80), byte(0xBF)
	switch {
	case 0xC2 <= c && c <= 0xDF:
		need = 1
	case c == 0xE0:
		need, lo = 2, 0xA0
	case 0xE1 <= c && c <= 0xEC, c == 0xEE, c == 0xEF:
		need = 2
	case c == 0xED:
		need, hi = 2, 0x9F
	case c == 0xF0:
		need, lo = 3, 0x90
	case 0xF1 <= c && c <= 0xF3:
		need = 3
	case c == 0xF4:
		need, hi = 3, 0x8F
	default:
		return 1
	}
	n := 1
	for n <= need && n < len(s) && lo <= s[n] && s[n] <= hi {
		n++
		lo, hi = 0x80, 0xBF
	}
	return n
}

func main() {
	list := make([]string, len(os.Args)-1)
	for i, a := range os.Args[1:] {
		list[i] = validUTF8(a)
	}
	r := run(list)
	if r.err != "" {
		if _, err := os.Stderr.WriteString(r.err); err != nil {
			os.Exit(1)
		}
	}
	if r.out != "" {
		if _, err := os.Stdout.WriteString(r.out); err != nil {
			os.Exit(1)
		}
	}
	os.Exit(r.code)
}
