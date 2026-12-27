package units

import (
	"errors"
	"math/big"
	"strings"
	"testing"
)

// conv returns the exact result of a conversion as a decimal with up to 12
// digits after the point.
func conv(t *testing.T, value, from, to string) string {
	t.Helper()
	r, err := ConvertText(value, from, to)
	if err != nil {
		t.Fatalf("ConvertText(%q, %q, %q): %v", value, from, to, err)
	}
	return FormatNumberTrimmed(r, 12)
}

// ratio returns the exact result as a canonical fraction, such as "5/9".
func ratio(t *testing.T, value, from, to string) string {
	t.Helper()
	r, err := ConvertText(value, from, to)
	if err != nil {
		t.Fatalf("ConvertText(%q, %q, %q): %v", value, from, to, err)
	}
	return r.RatString()
}

// found reports what Lookup did: ok:<id>, unknown:<input> or ambiguous:<choices>.
func found(s string) string {
	u, err := Lookup(s)
	var unknown *UnknownUnitError
	var ambiguous *AmbiguousUnitError
	switch {
	case err == nil:
		return "ok:" + u.ID
	case errors.As(err, &unknown):
		return "unknown:" + unknown.Input
	case errors.As(err, &ambiguous):
		return "ambiguous:" + strings.Join(ambiguous.Choices, ",")
	}
	return "error:" + err.Error()
}

// outcome reports what ConvertText did, naming the failure when it failed.
func outcome(value, from, to string) string {
	r, err := ConvertText(value, from, to)
	var invalid *InvalidNumberError
	var unknown *UnknownUnitError
	var ambiguous *AmbiguousUnitError
	var mismatch *DimensionMismatchError
	switch {
	case err == nil:
		return "ok:" + FormatNumberTrimmed(r, 12)
	case errors.As(err, &invalid):
		return "invalid:" + invalid.Input
	case errors.As(err, &unknown):
		return "unknown:" + unknown.Input
	case errors.As(err, &ambiguous):
		return "ambiguous:" + ambiguous.Input
	case errors.As(err, &mismatch):
		return "mismatch:" + mismatch.From + " " + mismatch.To + " " + mismatch.FromDimension.Name() + " " + mismatch.ToDimension.Name()
	}
	return "error:" + err.Error()
}

func num(t *testing.T, s string) *big.Rat {
	t.Helper()
	r, err := ParseValue(s)
	if err != nil {
		t.Fatalf("ParseValue(%q): %v", s, err)
	}
	return r
}

func lookupID(t *testing.T, s string) string {
	t.Helper()
	u, err := Lookup(s)
	if err != nil {
		t.Fatalf("Lookup(%q): %v", s, err)
	}
	return u.ID
}

func mustLookup(t *testing.T, s string) Unit {
	t.Helper()
	u, err := Lookup(s)
	if err != nil {
		t.Fatalf("Lookup(%q): %v", s, err)
	}
	return u
}

type convCase struct{ value, from, to, want string }

func checkConv(t *testing.T, cases []convCase) {
	t.Helper()
	for _, c := range cases {
		if got := conv(t, c.value, c.from, c.to); got != c.want {
			t.Errorf("%s %s -> %s = %s, want %s", c.value, c.from, c.to, got, c.want)
		}
	}
}

func TestLengthUsesInternationalYard(t *testing.T) {
	checkConv(t, []convCase{
		{"1", "mi", "km", "1.609344"},
		{"1", "in", "mm", "25.4"},
		{"1", "ft", "m", "0.3048"},
		{"1", "yd", "m", "0.9144"},
		{"1", "mi", "ft", "5280"},
		{"1", "nmi", "m", "1852"},
		{"1", "km", "cm", "100000"},
		{"10", "km", "mi", "6.213711922373"},
	})
	if got := ratio(t, "10", "km", "mi"); got != "78125/12573" {
		t.Errorf("10 km in mi = %s", got)
	}
}

func TestTemperatureIsExact(t *testing.T) {
	checkConv(t, []convCase{
		{"100", "C", "F", "212"},
		{"100", "C", "K", "373.15"},
		{"212", "F", "K", "373.15"},
		{"-40", "C", "F", "-40"},
		{"-40", "F", "C", "-40"},
		{"98.6", "F", "C", "37"},
		{"0", "K", "C", "-273.15"},
		{"0", "K", "F", "-459.67"},
	})
	if got := ratio(t, "1", "F", "C"); got != "-155/9" {
		t.Errorf("1 F in C = %s", got)
	}
}

func TestMassUsesInternationalPound(t *testing.T) {
	checkConv(t, []convCase{
		{"1", "lb", "kg", "0.45359237"},
		{"16", "oz", "lb", "1"},
		{"1", "st", "lb", "14"},
		{"1", "t", "kg", "1000"},
		{"1", "kg", "mg", "1000000"},
		{"1", "oz", "g", "28.349523125"},
	})
}

func TestUSAndImperialGallonsDiffer(t *testing.T) {
	checkConv(t, []convCase{
		{"1", "us-gal", "l", "3.785411784"},
		{"1", "imp-gal", "l", "4.54609"},
		{"1", "imp-gal", "ml", "4546.09"},
		{"1", "imp-gal", "us-gal", "1.200949925505"},
		{"1", "us-gal", "us-fl-oz", "128"},
		{"1", "imp-gal", "imp-fl-oz", "160"},
		{"1", "us-tbsp", "us-tsp", "3"},
		{"1", "us-cup", "ml", "236.5882365"},
		{"1", "imp-pt", "ml", "568.26125"},
		{"1", "us-pt", "ml", "473.176473"},
		{"1", "us-tsp", "ml", "4.92892159375"},
		{"1", "m3", "l", "1000"},
	})
	if got := ratio(t, "1", "imp-gal", "us-gal"); got != "568261250/473176473" {
		t.Errorf("1 imp-gal in us-gal = %s", got)
	}
}

func TestDataSizesKeepDecimalBinaryBitsAndBytesApart(t *testing.T) {
	checkConv(t, []convCase{
		{"1", "KiB", "B", "1024"},
		{"1", "kB", "B", "1000"},
		{"1536", "MiB", "GiB", "1.5"},
		{"1", "GB", "MB", "1000"},
		{"1", "TiB", "GiB", "1024"},
		{"1", "B", "bit", "8"},
		{"1", "MB", "Mb", "8"},
		{"1", "GiB", "GB", "1.073741824"},
	})
}

func TestRoundTripsAreExact(t *testing.T) {
	pairs := [][2]string{{"km", "mi"}, {"F", "C"}, {"C", "K"}, {"lb", "kg"}, {"us-gal", "imp-gal"}, {"us-tsp", "imp-fl-oz"}, {"MiB", "kB"}, {"oz", "st"}, {"nmi", "yd"}}
	values := []string{"0", "1", "-17.5", "98.6", "1/3", "123456789.123456789"}
	for _, p := range pairs {
		for _, v := range values {
			start := num(t, v)
			there, err := Convert(start, p[0], p[1])
			if err != nil {
				t.Fatal(err)
			}
			back, err := Convert(there, p[1], p[0])
			if err != nil {
				t.Fatal(err)
			}
			if back.Cmp(start) != 0 {
				t.Errorf("%s %s -> %s -> back = %s", v, p[0], p[1], back.RatString())
			}
		}
	}
}

func TestDifferentDimensionsAreRefused(t *testing.T) {
	for _, c := range [][4]string{
		{"1", "kg", "m", "mismatch:kg m mass length"},
		{"1", "C", "B", "mismatch:C B temperature data"},
		{"1", "l", "kg", "mismatch:l kg volume mass"},
	} {
		if got := outcome(c[0], c[1], c[2]); got != c[3] {
			t.Errorf("outcome(%v) = %s", c[:3], got)
		}
	}
	e := &DimensionMismatchError{From: "C", To: "MB", FromDimension: Temperature, ToDimension: Data}
	if e.Error() != "cannot convert C (temperature) to MB (data)" {
		t.Errorf("message = %q", e.Error())
	}
}

func TestUnknownUnitsAreRefused(t *testing.T) {
	for in, want := range map[string]string{"furlong": "unknown:furlong", "": "unknown:", "  ": "unknown:  ", " km": "unknown: km", "km\v": "unknown:km\v"} {
		if got := found(in); got != want {
			t.Errorf("found(%q) = %q, want %q", in, got, want)
		}
	}
	if got := outcome("1", "km", "parsec"); got != "unknown:parsec" {
		t.Error(got)
	}
	if got := outcome("1", "parsec", "km"); got != "unknown:parsec" {
		t.Error(got)
	}
	if got := (&UnknownUnitError{Input: "x"}).Error(); got != "unknown unit \"x\" (run `units list` to see supported units)" {
		t.Error(got)
	}
}

func TestAliasesAndCase(t *testing.T) {
	for in, want := range map[string]string{
		"kilometers": "km", "kilometres": "km", "KM": "km", "Kilometre": "km", " km\t": "km",
		"feet": "ft", "lbs": "lb", "Pounds": "lb",
		"°C": "C", "celsius": "C", "Fahrenheit": "F", "k": "K",
		"us gallon": "us-gal", "Imperial_Gallons": "imp-gal", "US fl. oz.": "us-fl-oz", "us -_ fl oz": "us-fl-oz",
		"tsp": "us-tsp", "mL": "ml", "L": "l", "m³": "m3",
		"Megabytes": "MB", "gibibytes": "GiB",
	} {
		if got := lookupID(t, in); got != want {
			t.Errorf("Lookup(%q) = %s, want %s", in, got, want)
		}
	}
	// The Kelvin sign is not ASCII and must not fold to "k".
	if got := found("K"); got != "unknown:K" {
		t.Errorf("Kelvin sign: %s", got)
	}
}

func TestBitsAndBytesStayDistinct(t *testing.T) {
	for in, want := range map[string]string{
		"MB": "ok:MB", "Mb": "ok:Mbit", "b": "ok:bit", "B": "ok:B", "megabits": "ok:Mbit",
		"mb": "ambiguous:Mb,MB", "MM": "ambiguous:mm", "kib": "ambiguous:KiB",
	} {
		if got := found(in); got != want {
			t.Errorf("found(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestBareVolumeNamesAreAmbiguous(t *testing.T) {
	for in, want := range map[string]string{
		"gal": "ambiguous:us-gal,imp-gal", "Pints": "ambiguous:us-pt,imp-pt",
		"fl oz": "ambiguous:us-fl-oz,imp-fl-oz", "cup": "ambiguous:us-cup,imp-cup", "ton": "ambiguous:t",
	} {
		if got := found(in); got != want {
			t.Errorf("found(%q) = %s, want %s", in, got, want)
		}
	}
	if got := outcome("1", "gal", "l"); got != "ambiguous:gal" {
		t.Error(got)
	}
	e := &AmbiguousUnitError{Input: "gal", Choices: []string{"us-gal", "imp-gal"}}
	if e.Error() != "ambiguous unit \"gal\": write us-gal or imp-gal" {
		t.Error(e.Error())
	}
}

func TestEveryIDLooksUpItsOwnUnit(t *testing.T) {
	for _, u := range All() {
		spellings := append(append([]string{u.ID}, u.Symbols...), u.Names...)
		for _, s := range spellings {
			if got := lookupID(t, s); got != u.ID {
				t.Errorf("Lookup(%q) = %s, want %s", s, got, u.ID)
			}
		}
	}
}

func TestListGroupsUnitsByDimension(t *testing.T) {
	want := map[Dimension]int{Length: 9, Mass: 7, Volume: 15, Temperature: 3, Data: 14}
	total := 0
	for _, d := range Dimensions() {
		if n := len(List(d)); n != want[d] {
			t.Errorf("List(%s) has %d units, want %d", d, n, want[d])
		}
		total += len(List(d))
	}
	if total != len(All()) {
		t.Errorf("dimensions cover %d of %d units", total, len(All()))
	}
	for in, want := range map[string]Dimension{"Length": Length, "data": Data, " weight\f": Mass, "TEMP": Temperature, "data-sizes": Data} {
		if d, err := ParseDimension(in); err != nil || d != want {
			t.Errorf("ParseDimension(%q) = %v, %v", in, d, err)
		}
	}
	_, err := ParseDimension("speed")
	var unknown *UnknownDimensionError
	if !errors.As(err, &unknown) || unknown.Input != "speed" {
		t.Errorf("ParseDimension(speed) = %v", err)
	}
}

func TestAllReturnsACopy(t *testing.T) {
	a := All()
	a[0].Names[0] = "changed"
	a[0].ID = "changed"
	if lookupID(t, "millimetre") != "mm" {
		t.Error("changing All() changed the table")
	}
}

func TestFormatting(t *testing.T) {
	gib := mustLookup(t, "GiB")
	for _, c := range []struct{ got, want string }{
		{Format(num(t, "1.5"), gib, 2), "1.50 GiB"},
		{Format(num(t, "2.5"), gib, 0), "3 GiB"},
		{Format(num(t, "-2.5"), gib, 0), "-3 GiB"},
		{Format(num(t, "-0.001"), gib, 2), "0.00 GiB"},
		{Format(num(t, "-0.4"), gib, 0), "0 GiB"},
		{FormatNumber(num(t, "1/3"), 4), "0.3333"},
		{FormatNumber(num(t, "2/3"), 4), "0.6667"},
		{FormatNumber(num(t, "-0.00005"), 4), "-0.0001"},
		{FormatNumberTrimmed(num(t, "1.5000"), 6), "1.5"},
		{FormatNumberTrimmed(num(t, "2"), 6), "2"},
		{FormatNumberTrimmed(num(t, "-0.0000001"), 6), "0"},
		{FormatNumberTrimmed(num(t, "100"), 0), "100"},
		{FormatNumberTrimmed(num(t, "10.0000004"), 6), "10"},
		{FormatTrimmed(num(t, "37"), mustLookup(t, "C"), 2), "37 °C"},
		{Format(num(t, "1"), mustLookup(t, "us-gal"), 1), "1.0 US gal"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}

func TestFormatPanicsOnTooManyDecimals(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("FormatNumber with 31 decimals did not panic")
		}
	}()
	FormatNumber(big.NewRat(1, 1), MaxDecimals+1)
}

func TestBestUnitPicksAReadableSize(t *testing.T) {
	mib := mustLookup(t, "MiB")
	for _, c := range []struct {
		value, unit string
		decimals    int
		want        string
	}{
		{"1536", "MiB", 2, "1.5 GiB"},
		{"0.5", "MiB", 2, "512 KiB"},
		{"1500", "m", 2, "1.5 km"},
		{"0.25", "m", 2, "25 cm"},
		{"1500", "kB", 2, "1.5 MB"},
		{"2048", "B", 2, "2 KiB"},
		{"0.001", "mm", 3, "0.001 mm"},
		{"-2000", "g", 2, "-2 kg"},
		{"48", "us-tsp", 2, "1 US cup"},
		{"98.6", "F", 1, "98.6 °F"},
		{"0", "MiB", 2, "0 MiB"},
		{"5000", "st", 2, "5000 st"},
	} {
		if got := FormatBest(num(t, c.value), mustLookup(t, c.unit), c.decimals); got != c.want {
			t.Errorf("FormatBest(%s %s) = %q, want %q", c.value, c.unit, got, c.want)
		}
	}
	if got := BestUnit(num(t, "1536"), mib).ID; got != "GiB" {
		t.Errorf("BestUnit(1536 MiB) = %s", got)
	}
}

func TestInvalidNumbersAreRefused(t *testing.T) {
	bad := []string{"", "abc", "1.2.3", "nan", "inf", "1e", "1,000", "1_000", " 5", "--5", "0x10", "1/0", "1e999", "1e31",
		"-", "+", ".", "1/", "/2", "1/2/3", "1e-31", "1e0030", "1e+", "1.5/2", "1/2e3", "e5", "++5", strings.Repeat("1", 65)}
	for _, s := range bad {
		if got := outcome(s, "m", "km"); got != "invalid:"+s {
			t.Errorf("outcome(%q) = %s", s, got)
		}
	}
	for in, want := range map[string]string{
		"1e30": "1000000000000000000000000000000", "-40": "-40", "+5": "5", ".5": "1/2", "5.": "5",
		"1.5e-3": "3/2000", "-1.5E+3": "-1500", "1e-30": "1/1000000000000000000000000000000", "-0": "0",
		"007": "7", "6/4": "3/2", "-0.0": "0", "1e030": "1000000000000000000000000000000",
		strings.Repeat("9", 64): strings.Repeat("9", 64),
	} {
		if got := num(t, in).RatString(); got != want {
			t.Errorf("ParseValue(%q) = %s, want %s", in, got, want)
		}
	}
	if got := (&InvalidNumberError{Input: "x"}).Error(); got != "invalid number \"x\"" {
		t.Error(got)
	}
}
