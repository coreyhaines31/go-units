package units

// The unit table. Every factor below is encoded from a published definition
// and is exact:
//
//   - SI and metric prefixes: powers of ten of the metre, kilogram, litre
//     (1 L = 1/1000 m³) and kelvin (0 °C = 273.15 K).
//   - The 1959 international yard and pound agreement: 1 yd = 0.9144 m and
//     1 lb = 0.45359237 kg; so 1 in = 25.4 mm, 1 ft = 0.3048 m and
//     1 mi = 1760 yd = 1609.344 m.
//   - The international nautical mile: 1852 m.
//   - US customary volume: 1 US gal = 231 in³ = 3.785411784 L; qt = gal/4,
//     pt = gal/8, cup = gal/16, fl oz = gal/128, tbsp = fl oz/2, tsp = tbsp/3.
//   - Imperial volume (UK Weights and Measures Act 1985): 1 imp gal =
//     4.54609 L; qt = gal/4, pt = gal/8, fl oz = gal/160; the imperial cup is
//     half a pint (10 imp fl oz).
//   - Avoirdupois: 1 oz = lb/16, 1 st = 14 lb.
//   - Fahrenheit: °F = °C × 9/5 + 32, so K = (°F + 459.67) × 5/9.
//   - Data: 1 B = 8 bit; SI prefixes are powers of 1000 and IEC 80000-13
//     binary prefixes are powers of 1024.

// US gallon in m³: 231 in³ = 231 × 0.0254³ m³ = 3785411784 / 10^12.
const (
	usGalNum = 3785411784
	usGalDen = 1000000000000
)

// Imperial gallon in m³: 4.54609 L = 454609 / 10^8.
const (
	impGalNum = 454609
	impGalDen = 100000000
)

// table lists every unit, grouped by dimension and, within a family, from
// small to large. Data-size symbols are case-sensitive (MB is a megabyte, Mb a
// megabit); their names ignore case.
var table = []Unit{
	// Length.
	{ID: "mm", Symbol: "mm", Name: "millimetre", Dimension: Length, System: "SI", Family: "metric", num: 1, den: 1000, Symbols: []string{"mm"}, Names: []string{"millimetre", "millimetres", "millimeter", "millimeters"}},
	{ID: "cm", Symbol: "cm", Name: "centimetre", Dimension: Length, System: "SI", Family: "metric", num: 1, den: 100, Symbols: []string{"cm"}, Names: []string{"cm", "centimetre", "centimetres", "centimeter", "centimeters"}},
	{ID: "m", Symbol: "m", Name: "metre", Dimension: Length, System: "SI", Family: "metric", num: 1, den: 1, Symbols: []string{"m"}, Names: []string{"metre", "metres", "meter", "meters"}},
	{ID: "km", Symbol: "km", Name: "kilometre", Dimension: Length, System: "SI", Family: "metric", num: 1000, den: 1, Symbols: []string{"km"}, Names: []string{"km", "kilometre", "kilometres", "kilometer", "kilometers"}},
	{ID: "in", Symbol: "in", Name: "inch", Dimension: Length, System: "international", Family: "imperial-length", num: 254, den: 10000, Symbols: []string{"in", "\""}, Names: []string{"in", "inch", "inches"}},
	{ID: "ft", Symbol: "ft", Name: "foot", Dimension: Length, System: "international", Family: "imperial-length", num: 3048, den: 10000, Symbols: []string{"ft", "'"}, Names: []string{"ft", "foot", "feet"}},
	{ID: "yd", Symbol: "yd", Name: "yard", Dimension: Length, System: "international", Family: "imperial-length", num: 9144, den: 10000, Symbols: []string{"yd"}, Names: []string{"yd", "yds", "yard", "yards"}},
	{ID: "mi", Symbol: "mi", Name: "mile", Dimension: Length, System: "international", Family: "imperial-length", num: 1609344, den: 1000, Symbols: []string{"mi"}, Names: []string{"mi", "mile", "miles", "statute-mile", "statute-miles"}},
	{ID: "nmi", Symbol: "nmi", Name: "nautical mile", Dimension: Length, System: "international", num: 1852, den: 1, Symbols: []string{"nmi", "NM"}, Names: []string{"nmi", "nautical-mile", "nautical-miles"}},

	// Mass.
	{ID: "mg", Symbol: "mg", Name: "milligram", Dimension: Mass, System: "SI", Family: "metric", num: 1, den: 1000000, Symbols: []string{"mg"}, Names: []string{"milligram", "milligrams", "milligramme", "milligrammes"}},
	{ID: "g", Symbol: "g", Name: "gram", Dimension: Mass, System: "SI", Family: "metric", num: 1, den: 1000, Symbols: []string{"g"}, Names: []string{"g", "gram", "grams", "gramme", "grammes"}},
	{ID: "kg", Symbol: "kg", Name: "kilogram", Dimension: Mass, System: "SI", Family: "metric", num: 1, den: 1, Symbols: []string{"kg"}, Names: []string{"kg", "kgs", "kilogram", "kilograms", "kilogramme", "kilogrammes", "kilo", "kilos"}},
	{ID: "t", Symbol: "t", Name: "tonne", Dimension: Mass, System: "metric", Family: "metric", num: 1000, den: 1, Symbols: []string{"t"}, Names: []string{"t", "tonne", "tonnes", "metric-ton", "metric-tons"}},
	{ID: "oz", Symbol: "oz", Name: "ounce", Dimension: Mass, System: "international", Family: "avoirdupois", num: 45359237, den: 1600000000, Symbols: []string{"oz"}, Names: []string{"oz", "ounce", "ounces"}},
	{ID: "lb", Symbol: "lb", Name: "pound", Dimension: Mass, System: "international", Family: "avoirdupois", num: 45359237, den: 100000000, Symbols: []string{"lb"}, Names: []string{"lb", "lbs", "pound", "pounds"}},
	{ID: "st", Symbol: "st", Name: "stone", Dimension: Mass, System: "imperial", num: 635029318, den: 100000000, Symbols: []string{"st"}, Names: []string{"st", "stone", "stones"}},

	// Volume.
	{ID: "ml", Symbol: "mL", Name: "millilitre", Dimension: Volume, System: "metric", Family: "metric", num: 1, den: 1000000, Symbols: []string{"ml", "mL"}, Names: []string{"millilitre", "millilitres", "milliliter", "milliliters"}},
	{ID: "l", Symbol: "L", Name: "litre", Dimension: Volume, System: "metric", Family: "metric", num: 1, den: 1000, Symbols: []string{"l", "L"}, Names: []string{"l", "litre", "litres", "liter", "liters"}},
	{ID: "m3", Symbol: "m³", Name: "cubic metre", Dimension: Volume, System: "SI", Family: "metric", num: 1, den: 1, Symbols: []string{"m3", "m³", "m^3"}, Names: []string{"cubic-metre", "cubic-metres", "cubic-meter", "cubic-meters"}},
	{ID: "us-tsp", Symbol: "US tsp", Name: "US teaspoon", Dimension: Volume, System: "US customary", Family: "us-volume", num: usGalNum, den: usGalDen * 768, Symbols: []string{}, Names: []string{"us-tsp", "tsp", "tsps", "teaspoon", "teaspoons", "us-teaspoon", "us-teaspoons"}},
	{ID: "us-tbsp", Symbol: "US tbsp", Name: "US tablespoon", Dimension: Volume, System: "US customary", Family: "us-volume", num: usGalNum, den: usGalDen * 256, Symbols: []string{}, Names: []string{"us-tbsp", "tbsp", "tbsps", "tablespoon", "tablespoons", "us-tablespoon", "us-tablespoons"}},
	{ID: "us-fl-oz", Symbol: "US fl oz", Name: "US fluid ounce", Dimension: Volume, System: "US customary", Family: "us-volume", num: usGalNum, den: usGalDen * 128, Symbols: []string{}, Names: []string{"us-fl-oz", "us-floz", "us-fluid-ounce", "us-fluid-ounces", "fl-oz-us"}},
	{ID: "us-cup", Symbol: "US cup", Name: "US cup", Dimension: Volume, System: "US customary", Family: "us-volume", num: usGalNum, den: usGalDen * 16, Symbols: []string{}, Names: []string{"us-cup", "us-cups", "cup-us"}},
	{ID: "us-pt", Symbol: "US pt", Name: "US pint", Dimension: Volume, System: "US customary", Family: "us-volume", num: usGalNum, den: usGalDen * 8, Symbols: []string{}, Names: []string{"us-pt", "us-pint", "us-pints", "pt-us"}},
	{ID: "us-qt", Symbol: "US qt", Name: "US quart", Dimension: Volume, System: "US customary", Family: "us-volume", num: usGalNum, den: usGalDen * 4, Symbols: []string{}, Names: []string{"us-qt", "us-quart", "us-quarts", "qt-us"}},
	{ID: "us-gal", Symbol: "US gal", Name: "US gallon", Dimension: Volume, System: "US customary", Family: "us-volume", num: usGalNum, den: usGalDen, Symbols: []string{}, Names: []string{"us-gal", "us-gallon", "us-gallons", "gal-us"}},
	{ID: "imp-fl-oz", Symbol: "imp fl oz", Name: "imperial fluid ounce", Dimension: Volume, System: "imperial", Family: "imperial-volume", num: impGalNum, den: impGalDen * 160, Symbols: []string{}, Names: []string{"imp-fl-oz", "imp-floz", "imperial-fl-oz", "imperial-fluid-ounce", "imperial-fluid-ounces", "uk-fl-oz"}},
	{ID: "imp-cup", Symbol: "imp cup", Name: "imperial cup", Dimension: Volume, System: "imperial", Family: "imperial-volume", num: impGalNum, den: impGalDen * 16, Symbols: []string{}, Names: []string{"imp-cup", "imp-cups", "imperial-cup", "imperial-cups", "uk-cup"}},
	{ID: "imp-pt", Symbol: "imp pt", Name: "imperial pint", Dimension: Volume, System: "imperial", Family: "imperial-volume", num: impGalNum, den: impGalDen * 8, Symbols: []string{}, Names: []string{"imp-pt", "imperial-pint", "imperial-pints", "uk-pint", "uk-pt"}},
	{ID: "imp-qt", Symbol: "imp qt", Name: "imperial quart", Dimension: Volume, System: "imperial", Family: "imperial-volume", num: impGalNum, den: impGalDen * 4, Symbols: []string{}, Names: []string{"imp-qt", "imperial-quart", "imperial-quarts", "uk-quart", "uk-qt"}},
	{ID: "imp-gal", Symbol: "imp gal", Name: "imperial gallon", Dimension: Volume, System: "imperial", Family: "imperial-volume", num: impGalNum, den: impGalDen, Symbols: []string{}, Names: []string{"imp-gal", "imperial-gallon", "imperial-gallons", "uk-gal", "uk-gallon", "uk-gallons"}},

	// Temperature.
	{ID: "C", Symbol: "°C", Name: "degree Celsius", Dimension: Temperature, System: "SI", num: 1, den: 1, offNum: 27315, offDen: 100, Symbols: []string{"C", "°C", "℃"}, Names: []string{"c", "°c", "degc", "deg-c", "celsius", "degree-celsius", "degrees-celsius", "centigrade"}},
	{ID: "F", Symbol: "°F", Name: "degree Fahrenheit", Dimension: Temperature, System: "US customary", num: 5, den: 9, offNum: 45967, offDen: 180, Symbols: []string{"F", "°F", "℉"}, Names: []string{"f", "°f", "degf", "deg-f", "fahrenheit", "degree-fahrenheit", "degrees-fahrenheit"}},
	{ID: "K", Symbol: "K", Name: "kelvin", Dimension: Temperature, System: "SI", num: 1, den: 1, Symbols: []string{"K"}, Names: []string{"k", "kelvin", "kelvins"}},

	// Data.
	{ID: "bit", Symbol: "bit", Name: "bit", Dimension: Data, System: "IEC", Family: "bits", num: 1, den: 1, Symbols: []string{"b"}, Names: []string{"bit", "bits"}},
	{ID: "kbit", Symbol: "kbit", Name: "kilobit", Dimension: Data, System: "SI", Family: "bits", num: 1000, den: 1, Symbols: []string{"kb", "Kb"}, Names: []string{"kbit", "kbits", "kilobit", "kilobits"}},
	{ID: "Mbit", Symbol: "Mbit", Name: "megabit", Dimension: Data, System: "SI", Family: "bits", num: 1000000, den: 1, Symbols: []string{"Mb"}, Names: []string{"mbit", "mbits", "megabit", "megabits"}},
	{ID: "Gbit", Symbol: "Gbit", Name: "gigabit", Dimension: Data, System: "SI", Family: "bits", num: 1000000000, den: 1, Symbols: []string{"Gb"}, Names: []string{"gbit", "gbits", "gigabit", "gigabits"}},
	{ID: "Tbit", Symbol: "Tbit", Name: "terabit", Dimension: Data, System: "SI", Family: "bits", num: 1000000000000, den: 1, Symbols: []string{"Tb"}, Names: []string{"tbit", "tbits", "terabit", "terabits"}},
	{ID: "B", Symbol: "B", Name: "byte", Dimension: Data, System: "IEC", Family: "bytes", num: 8, den: 1, Symbols: []string{"B"}, Names: []string{"byte", "bytes", "octet", "octets"}},
	{ID: "kB", Symbol: "kB", Name: "kilobyte", Dimension: Data, System: "SI", Family: "bytes-si", num: 8000, den: 1, Symbols: []string{"kB", "KB"}, Names: []string{"kilobyte", "kilobytes"}},
	{ID: "MB", Symbol: "MB", Name: "megabyte", Dimension: Data, System: "SI", Family: "bytes-si", num: 8000000, den: 1, Symbols: []string{"MB"}, Names: []string{"megabyte", "megabytes"}},
	{ID: "GB", Symbol: "GB", Name: "gigabyte", Dimension: Data, System: "SI", Family: "bytes-si", num: 8000000000, den: 1, Symbols: []string{"GB"}, Names: []string{"gigabyte", "gigabytes"}},
	{ID: "TB", Symbol: "TB", Name: "terabyte", Dimension: Data, System: "SI", Family: "bytes-si", num: 8000000000000, den: 1, Symbols: []string{"TB"}, Names: []string{"terabyte", "terabytes"}},
	{ID: "KiB", Symbol: "KiB", Name: "kibibyte", Dimension: Data, System: "IEC", Family: "bytes-iec", num: 8192, den: 1, Symbols: []string{"KiB"}, Names: []string{"kibibyte", "kibibytes"}},
	{ID: "MiB", Symbol: "MiB", Name: "mebibyte", Dimension: Data, System: "IEC", Family: "bytes-iec", num: 8388608, den: 1, Symbols: []string{"MiB"}, Names: []string{"mebibyte", "mebibytes"}},
	{ID: "GiB", Symbol: "GiB", Name: "gibibyte", Dimension: Data, System: "IEC", Family: "bytes-iec", num: 8589934592, den: 1, Symbols: []string{"GiB"}, Names: []string{"gibibyte", "gibibytes"}},
	{ID: "TiB", Symbol: "TiB", Name: "tebibyte", Dimension: Data, System: "IEC", Family: "bytes-iec", num: 8796093022208, den: 1, Symbols: []string{"TiB"}, Names: []string{"tebibyte", "tebibytes"}},
}

// All returns every supported unit, grouped by dimension and, within a family,
// from small to large. The caller owns the returned slice.
func All() []Unit {
	out := make([]Unit, len(table))
	for i, u := range table {
		out[i] = u.clone()
	}
	return out
}

// List returns the units of dimension d, in table order.
func List(d Dimension) []Unit {
	var out []Unit
	for _, u := range table {
		if u.Dimension == d {
			out = append(out, u.clone())
		}
	}
	return out
}

// clone copies u's slices so callers cannot change the table.
func (u Unit) clone() Unit {
	u.Symbols = append([]string{}, u.Symbols...)
	u.Names = append([]string{}, u.Names...)
	return u
}

// ambiguousChoices returns the ids to write instead of a spelling that names a
// quantity measured differently in US customary and imperial units, or a bare
// ton. folded is matched ignoring ASCII case.
func ambiguousChoices(folded string) []string {
	switch folded {
	case "gal", "gals", "gallon", "gallons":
		return []string{"us-gal", "imp-gal"}
	case "qt", "qts", "quart", "quarts":
		return []string{"us-qt", "imp-qt"}
	case "pt", "pts", "pint", "pints":
		return []string{"us-pt", "imp-pt"}
	case "cup", "cups":
		return []string{"us-cup", "imp-cup"}
	case "fl-oz", "floz", "fluid-ounce", "fluid-ounces":
		return []string{"us-fl-oz", "imp-fl-oz"}
	case "ton", "tons":
		return []string{"t"}
	}
	return nil
}
