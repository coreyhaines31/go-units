package main

import (
	"os"
	"strings"
	"testing"
)

func TestConvertPrintsResultAndTargetSymbol(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"convert", "10", "km", "mi"}, "6.213712 mi\n"},
		{[]string{"convert", "98.6", "F", "C"}, "37 °C\n"},
		{[]string{"convert", "1", "imp-gal", "l"}, "4.54609 L\n"},
		{[]string{"convert", "1", "us-gal", "l"}, "3.785412 L\n"},
		{[]string{"convert", "1", "us-gal", "l", "-d", "9"}, "3.785411784 L\n"},
		{[]string{"convert", "1536", "MiB", "GiB"}, "1.5 GiB\n"},
		{[]string{"convert", "-40", "C", "F"}, "-40 °F\n"},
		{[]string{"convert", "-.5", "m", "cm"}, "-50 cm\n"},
		{[]string{"convert", "2", "us fl oz", "ml", "--decimals", "2"}, "59.15 mL\n"},
		// Picks a readable unit without a target or with auto.
		{[]string{"convert", "1536", "MiB"}, "1.5 GiB\n"},
		{[]string{"convert", "2500", "m", "auto"}, "2.5 km\n"},
		{[]string{"convert", "100", "C", "AUTO"}, "100 °C\n"},
		// Decimals fix the digits after the point.
		{[]string{"convert", "1", "m", "ft", "--decimals", "3"}, "3.281 ft\n"},
		{[]string{"convert", "1", "m", "ft", "--decimals=0"}, "3 ft\n"},
		{[]string{"-d", "2", "convert", "1536", "MiB", "GiB"}, "1.50 GiB\n"},
		{[]string{"convert", "1", "m", "ft", "-d", "+3"}, "3.281 ft\n"},
		{[]string{"convert", "-0.0000001", "m", "m"}, "0 m\n"},
	} {
		r := run(c.args)
		if r.code != 0 || r.out != c.want || r.err != "" {
			t.Errorf("run(%q) = %d %q %q, want %q", c.args, r.code, r.out, r.err, c.want)
		}
	}
}

func TestDecimalsOutOfRangeIsAUsageError(t *testing.T) {
	for _, d := range []string{"31", "-1", "", "3.0", "1_0", " 3", "99999999999999999999"} {
		r := run([]string{"convert", "1", "m", "ft", "--decimals", d})
		if r.code != 2 || r.out != "" || r.err != "units: --decimals takes a whole number from 0 to 30\nRun `units --help` for usage.\n" {
			t.Errorf("--decimals %q: %d %q %q", d, r.code, r.out, r.err)
		}
	}
	if r := run([]string{"convert", "1", "m", "ft", "-d"}); r.code != 2 {
		t.Errorf("-d without a value: %d", r.code)
	}
	// -d takes the next argument even when it looks like an option.
	if r := run([]string{"convert", "1", "m", "-d", "--json"}); r.code != 2 || r.out != "" {
		t.Errorf("-d --json: %d %q", r.code, r.out)
	}
}

func TestJSONOutputForAConversion(t *testing.T) {
	r := run([]string{"convert", "10", "km", "mi", "--json"})
	want := `{"value":"10","from":"km","to":"mi","dimension":"length","result":6.213712,"text":"6.213712 mi","exact":"78125/12573"}` + "\n"
	if r.code != 0 || r.out != want {
		t.Errorf("got %d %q", r.code, r.out)
	}
	r = run([]string{"--json", "convert", "100", "C", "K"})
	if !strings.Contains(r.out, `"result":373.15`) || !strings.Contains(r.out, `"exact":"373.15"`) {
		t.Errorf("got %q", r.out)
	}
	r = run([]string{"convert", "-0.0000001", "m", "--json"})
	want = `{"value":"-0.0000001","from":"m","to":"mm","dimension":"length","result":-0.0001,"text":"-0.0001 mm","exact":"-0.0001"}` + "\n"
	if r.out != want {
		t.Errorf("got %q", r.out)
	}
}

func TestBadInputExits1WithAMessage(t *testing.T) {
	for _, c := range []struct {
		args []string
		err  string
	}{
		{[]string{"convert", "1", "kg", "m"}, "units: cannot convert kg (mass) to m (length)\n"},
		{[]string{"convert", "1", "furlong", "m"}, "units: unknown unit \"furlong\" (run `units list` to see supported units)\n"},
		{[]string{"convert", "1.2.3", "m", "km"}, "units: invalid number \"1.2.3\"\n"},
		{[]string{"convert", "-", "m", "km"}, "units: invalid number \"-\"\n"},
		{[]string{"convert", "1", "gal", "l"}, "units: ambiguous unit \"gal\": write us-gal or imp-gal\n"},
		{[]string{"list", "speed"}, "units: unknown dimension \"speed\" (use length, mass, volume, temperature or data)\n"},
		{[]string{"info", "parsec"}, "units: unknown unit \"parsec\" (run `units list` to see supported units)\n"},
		// The number is checked before the units, and the source before the target.
		{[]string{"convert", "x", "y", "z"}, "units: invalid number \"x\"\n"},
		{[]string{"convert", "1", "x", "kg"}, "units: unknown unit \"x\" (run `units list` to see supported units)\n"},
	} {
		r := run(c.args)
		if r.code != 1 || r.out != "" || r.err != c.err {
			t.Errorf("run(%q) = %d %q %q, want %q", c.args, r.code, r.out, r.err, c.err)
		}
	}
}

func TestBadInputWithJSONReportsTheErrorAsJSON(t *testing.T) {
	for _, c := range []struct {
		args []string
		code int
		out  string
	}{
		{[]string{"convert", "1", "kg", "m", "--json"}, 1, `{"error":{"code":"dimension_mismatch","message":"cannot convert kg (mass) to m (length)"}}`},
		{[]string{"convert", "x", "m", "km", "--json"}, 1, `{"error":{"code":"invalid_number","message":"invalid number \"x\""}}`},
		{[]string{"info", "gal", "--json"}, 1, `{"error":{"code":"ambiguous_unit","message":"ambiguous unit \"gal\": write us-gal or imp-gal"}}`},
		{[]string{"list", "speed", "--json"}, 1, `{"error":{"code":"unknown_dimension","message":"unknown dimension \"speed\" (use length, mass, volume, temperature or data)"}}`},
		{[]string{"frobnicate", "--json"}, 2, `{"error":{"code":"usage","message":"unknown command \"frobnicate\""}}`},
		{[]string{"--json"}, 2, `{"error":{"code":"usage","message":"missing command"}}`},
		// Control characters use short escapes where JSON has them; non-ASCII stays as is.
		{[]string{"info", "a\"b\\<é>&\t\x01\u2028", "--json"}, 1, "{\"error\":{\"code\":\"unknown_unit\",\"message\":\"unknown unit \\\"a\\\"b\\\\<é>&\\t\\u0001\u2028\\\" (run `units list` to see supported units)\"}}"},
	} {
		r := run(c.args)
		if r.code != c.code || r.err != "" || r.out != c.out+"\n" {
			t.Errorf("run(%q) = %d %q %q, want %q", c.args, r.code, r.out, r.err, c.out)
		}
	}
}

func TestUsageErrorsExit2(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"frobnicate"},
		{"convert", "1"},
		{"convert", "1", "us", "fl", "oz", "ml"},
		{"convert", "1", "m", "ft", "--bogus"},
		{"convert", "1", "m", "ft", "-d=3"},
		{"convert", "--5", "m", "cm"},
		{"list", "length", "mass"},
		{"info"},
		{"info", "a", "b"},
	} {
		r := run(args)
		if r.code != 2 || r.out != "" || !strings.HasSuffix(r.err, "\nRun `units --help` for usage.\n") {
			t.Errorf("run(%q) = %d %q %q", args, r.code, r.out, r.err)
		}
	}
	// Only the first problem is reported.
	if r := run([]string{"convert", "1", "m", "ft", "--bogus", "--decimals", "99"}); r.err != "units: unknown option \"--bogus\"\nRun `units --help` for usage.\n" {
		t.Errorf("got %q", r.err)
	}
}

func TestHelpAndVersion(t *testing.T) {
	h := run([]string{"--help"})
	if h.code != 0 || !strings.Contains(h.out, "units convert <value> <from>") || !strings.Contains(h.out, "--json") {
		t.Errorf("--help = %d %q", h.code, h.out)
	}
	for _, args := range [][]string{{"help"}, {"help", "x"}, {"convert", "-h"}, {"--version", "--help"}, {"--bogus", "-h"}} {
		if r := run(args); r.code != 0 || r.out != h.out {
			t.Errorf("run(%q) did not print the help", args)
		}
	}
	if r := run([]string{"--version"}); r.out != "units "+version+"\n" {
		t.Errorf("--version = %q", r.out)
	}
	if r := run([]string{"-V"}); r.out != "units 0.1.0\n" {
		t.Errorf("-V = %q", r.out)
	}
}

func TestListPrintsUnitsWithTheirDefinitions(t *testing.T) {
	r := run([]string{"list", "length"})
	if r.code != 0 || !strings.Contains(r.out, "1 mi = 1609.344 m") || strings.Contains(r.out, "kg") {
		t.Errorf("list length = %d %q", r.code, r.out)
	}
	temp := run([]string{"list", "temperature"}).out
	if !strings.Contains(temp, "K = C + 273.15") || !strings.Contains(temp, "K = F × 5/9 + 45967/180") {
		t.Errorf("list temperature = %q", temp)
	}
	all := run([]string{"list"}).out
	if !strings.Contains(all, "length (base unit: m)") || !strings.Contains(all, "data (base unit: bit)") {
		t.Errorf("list = %q", all)
	}
}

func TestListAndInfoAsJSON(t *testing.T) {
	j := run([]string{"list", "mass", "--json"}).out
	if !strings.HasPrefix(j, `[{"id":"mg"`) || !strings.Contains(j, `"factor":"0.45359237"`) {
		t.Errorf("list mass --json = %q", j)
	}
	i := run([]string{"info", "kilometres", "--json"}).out
	if !strings.HasPrefix(i, `{"id":"km","symbol":"km","name":"kilometre","dimension":"length"`) {
		t.Errorf("info kilometres --json = %q", i)
	}
	text := run([]string{"info", "lbs"}).out
	if !strings.Contains(text, "definition: 1 lb = 0.45359237 kg") {
		t.Errorf("info lbs = %q", text)
	}
}

func TestInfoText(t *testing.T) {
	want := "id:         C\nsymbol:     °C\nname:       degree Celsius\ndimension:  temperature\nsystem:     SI\n" +
		"definition: K = C + 273.15\nspellings:  C, °C, ℃, c, °c, degc, deg-c, celsius, degree-celsius, degrees-celsius, centigrade"
	if r := run([]string{"info", "celsius"}); r.code != 0 || r.out != want {
		t.Errorf("info celsius = %q", r.out)
	}
}

// The files in testdata are the output of the Blood version of units. They pin
// every unit record, definition and spelling, and the help text.
func TestOutputMatchesBloodVersion(t *testing.T) {
	for file, args := range map[string][]string{
		"testdata/list.txt":  {"list"},
		"testdata/list.json": {"list", "--json"},
		"testdata/help.txt":  {"--help"},
	} {
		want, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if got := run(args).out; got != string(want) {
			t.Errorf("units %s differs from %s:\n%s", strings.Join(args, " "), file, got)
		}
	}
}

func TestValidUTF8ReplacesMaximalSubparts(t *testing.T) {
	for in, want := range map[string]string{
		"km":               "km",
		"\xff\xfe":         "\uFFFD\uFFFD",
		"\xe2\x80":         "\uFFFD",
		"\xe2\x80X":        "\uFFFDX",
		"\xf0\x9f\x98":     "\uFFFD",
		"\xc0\xaf":         "\uFFFD\uFFFD",
		"\xed\xa0\x80":     "\uFFFD\uFFFD\uFFFD",
		"\xf4\x90\x80\x80": "\uFFFD\uFFFD\uFFFD\uFFFD",
		"a\xe0\xa0":        "a\uFFFD",
	} {
		if got := validUTF8(in); got != want {
			t.Errorf("validUTF8(%q) = %q, want %q", in, got, want)
		}
	}
}
