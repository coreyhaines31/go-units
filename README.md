# go-units

Go library and CLI that converts and formats length, mass, volume, temperature, and data sizes.

This is the Go version of [blood-units](https://github.com/coreyhaines31/blood-units), with the same behavior and output. A Rust version is [rust-units](https://github.com/coreyhaines31/rust-units).

`go-units` converts a value between units of the same dimension using exact fractions, so 1 mi is exactly 1.609344 km and 98.6 °F is exactly 37 °C. It accepts common names and aliases, refuses to mix dimensions, and formats a value with a chosen number of decimals, optionally picking a readable unit (1536 MiB shows as 1.5 GiB). It is an embeddable library for other Go code plus a small `units` command. It makes no network calls, needs no account, and collects nothing.

## Supported units

| Dimension | Units (ids) |
|---|---|
| length | `mm`, `cm`, `m`, `km`, `in`, `ft`, `yd`, `mi`, `nmi` |
| mass | `mg`, `g`, `kg`, `t`, `oz`, `lb`, `st` |
| volume | `ml`, `l`, `m3`, `us-tsp`, `us-tbsp`, `us-fl-oz`, `us-cup`, `us-pt`, `us-qt`, `us-gal`, `imp-fl-oz`, `imp-cup`, `imp-pt`, `imp-qt`, `imp-gal` |
| temperature | `C`, `F`, `K` |
| data | `bit`, `kbit`, `Mbit`, `Gbit`, `Tbit`, `B`, `kB`, `MB`, `GB`, `TB` (powers of 1000), `KiB`, `MiB`, `GiB`, `TiB` (powers of 1024) |

`units list` prints every unit with its symbol, name and exact definition, and `units info <unit>` prints every spelling one unit accepts.

### How spellings match

- Names and aliases ignore case: `km`, `KM`, `kilometers`, `Kilometres` all mean the kilometre. Spaces, underscores and hyphens are interchangeable and dots are ignored, so `us fl oz`, `us_fl_oz` and `US fl. oz.` are the same.
- Data-size symbols keep their case, so bits and bytes stay distinct: `MB` is a megabyte, `Mb` a megabit, `b` a bit and `B` a byte. `mb` is refused as ambiguous. Names such as `megabytes` and `megabits` still ignore case.
- Bare `gal`, `qt`, `pt`, `cup` and `fl oz` are refused because US customary and imperial units differ. Write `us-gal` or `imp-gal`, and so on. `tsp` and `tbsp` mean the US units.
- Converting between dimensions, such as `kg` to `m`, fails with a `*DimensionMismatchError`.

### Numbers

Values are exact rational numbers (`*big.Rat` from Go's `math/big`), never floating point. Every factor is stored as an exact fraction of its dimension's base unit (m, kg, m³, K, bit), and temperatures add an exact offset. A conversion multiplies and divides fractions, so results carry no rounding error until you format them, and a round trip returns the starting value exactly.

Input numbers may be integers (`-40`), decimals (`98.6`, `.5`), scientific notation (`1.5e3`, exponent at most 30) or fractions (`1/3`), up to 64 characters. Spaces, digit separators, `nan` and `inf` are refused with an `*InvalidNumberError`. Formatting rounds halves away from zero.

## Build

Install Go 1.24 or newer, then build from the repository root:

```sh
go build -o units ./cmd/units
go test ./...
```

Or install the command with `go install github.com/coreyhaines31/go-units/cmd/units@latest`.

There are no dependencies outside the Go standard library. `tools/smoke.sh ./units` runs the CLI smoke test that CI runs.

## CLI

```text
$ units convert 10 km mi
6.213712 mi
$ units convert 98.6 F C
37 °C
$ units convert 1 imp-gal l
4.54609 L
$ units convert 1 us-gal l --decimals 9
3.785411784 L
$ units convert 1536 MiB GiB
1.5 GiB
$ units convert 1536 MiB          # no target: pick a readable unit
1.5 GiB
$ units convert 1 m ft --decimals 3
3.281 ft
$ units convert 10 km mi --json
{"value":"10","from":"km","to":"mi","dimension":"length","result":6.213712,"text":"6.213712 mi","exact":"78125/12573"}
$ units convert 1 kg m
units: cannot convert kg (mass) to m (length)
$ units list length
length (base unit: m)
  mm        mm         millimetre            1 mm = 0.001 m
  ...
```

- `units convert <value> <from> [<to> | auto]` converts. Without `--decimals`, results round to at most 6 digits after the decimal point with trailing zeros removed (`1 us-gal l` prints `3.785412 L`); `--decimals N` (0 to 30) prints exactly N digits. With `--json`, `exact` holds the exact result as a decimal, or as a fraction when the decimal repeats.
- `units list [dimension]` and `units info <unit>` describe units; both take `--json`.
- `--help` prints usage and `--version` the version.
- The exit status is 0 on success, 1 for bad input (an invalid number, an unknown or ambiguous unit, or mismatched dimensions) and 2 for a usage error. With `--json`, errors are printed on standard output as `{"error":{"code":"...","message":"..."}}`.

## Library

```sh
go get github.com/coreyhaines31/go-units
```

```go
import units "github.com/coreyhaines31/go-units"

// Convert text input and format the result.
c, err := units.ConvertText("98.6", "F", "C") // exactly 37
celsius, _ := units.Lookup("C")
shown := units.FormatTrimmed(c, celsius, 2) // "37 °C"

// Convert an exact value between two spellings.
km, _ := units.ParseValue("10")
mi, err := units.Convert(km, "kilometres", "mi") // exactly 78125/12573
mile, _ := units.Lookup("mi")
text := units.Format(mi, mile, 3) // "6.214 mi"

// Pick a readable unit for display.
mib, _ := units.Lookup("MiB")
v, _ := units.ParseValue("1536")
units.FormatBest(v, mib, 2) // "1.5 GiB"

// Handle errors.
_, err = units.ConvertText("1", "kg", "m")
var mismatch *units.DimensionMismatchError
if errors.As(err, &mismatch) {
	// kg is mass, m is length
}
```

Main functions:

| Function | What it does |
|---|---|
| `Lookup(s) (Unit, error)` | finds a unit by id, symbol, name or alias; fails `*UnknownUnitError` or `*AmbiguousUnitError` |
| `ParseValue(s) (*big.Rat, error)` | parses a number exactly; fails `*InvalidNumberError` |
| `ConvertUnits(v, from, to)`, `Convert(v, "from", "to")`, `ConvertText("v", "from", "to")` | convert exactly; fail `*DimensionMismatchError` (and the lookup and number errors) |
| `Format(v, unit, decimals)`, `FormatTrimmed(v, unit, maxDecimals)`, `FormatNumber(v, decimals)`, `FormatNumberTrimmed(v, maxDecimals)` | format with a fixed or maximum number of decimals (0 to 30; more panics) |
| `BestUnit(v, unit)`, `FormatBest(v, unit, maxDecimals)`, `Ladder(unit)` | pick the largest unit on the same ladder in which the value is at least 1 |
| `All()`, `List(dimension)`, `Dimensions()`, `ParseDimension(s)` | enumerate units and dimensions |

Every error type's `Error()` returns a one-line English description. `Unit.Factor()` and `Unit.Offset()` return the exact definition: a value `v` in a unit equals `v × factor + offset` in the base unit.

## Limits of v1

- Only the five dimensions and the units above. No speed, area, pressure, energy, time or compound units (such as km/h), and no unit arithmetic.
- No US survey foot or mile, US dry measures, troy or apothecary weights, US short or long tons (a bare `ton` is refused; `t` is the metric tonne), or Rankine.
- `BestUnit` walks one ladder: metric, imperial length, avoirdupois, US volume, imperial volume, decimal bytes, binary bytes or bits. It never switches systems, and a plain `B` uses the binary ladder.
- English names only, and numbers use `.` as the decimal point. Formatting does not add digit grouping or localize symbols.

## Data source and license

No third-party dataset is bundled. The conversion factors are encoded from standard definitions: SI and its prefixes, the international yard and pound agreement of 1959 (1 yd = 0.9144 m, 1 lb = 0.45359237 kg), US customary volume (1 US gal = 231 in³), imperial volume (1 imp gal = 4.54609 L, UK Weights and Measures Act 1985), the Fahrenheit scale, and the binary prefixes named in IEC 80000-13. No standards text is copied. [NOTICE](NOTICE) lists each definition. The unit table is the same as the Blood version's, and the CLI tests compare `units list` and `units list --json` with output captured from the Blood CLI.

go-units is MIT licensed ([LICENSE](LICENSE), Copyright (c) 2026 Corey Haines). It uses only the Go standard library.

## Related

[Calculators for Life](https://calculatorsforlife.com) is a collection of free online calculators and cost estimators.

## Other Go base libraries

- [go-currency](https://github.com/coreyhaines31/go-currency): looks up ISO 4217 currencies and their minor units, and rounds and formats an amount for a locale
- [go-countries](https://github.com/coreyhaines31/go-countries): normalizes country names and codes to ISO 3166 codes and lists states and provinces
- [go-language-tags](https://github.com/coreyhaines31/go-language-tags): parses and canonicalizes BCP 47 language tags and reports the language and script
- [go-holidays](https://github.com/coreyhaines31/go-holidays): checks public holidays and business days for a country and adds a number of business days
- [go-recurrence](https://github.com/coreyhaines31/go-recurrence): parses an iCalendar RRULE and lists the dates it produces
- [go-file-types](https://github.com/coreyhaines31/go-file-types): identifies a file from its leading bytes and extension and returns the MIME type
- [go-slugs](https://github.com/coreyhaines31/go-slugs): turns a title into a URL slug, including accents and non-Latin scripts
- [go-cron](https://github.com/coreyhaines31/go-cron): parses a cron expression and returns the next run times
- [go-test-data](https://github.com/coreyhaines31/go-test-data): generates fake names, emails, addresses, and dates from a seed
