// Package units converts and formats length, mass, volume, temperature and
// data sizes using exact rational arithmetic.
//
// Every factor is stored as an exact fraction of its dimension's base unit
// (m, kg, m³, K, bit), and temperatures add an exact offset, so conversions
// carry no rounding error until a value is formatted. Values are *big.Rat.
package units

import (
	"math/big"
	"strings"
)

// A Dimension is a physical dimension. Conversion only works between units of
// one dimension.
type Dimension int

// The supported dimensions, in the order Dimensions returns them.
const (
	Length Dimension = iota
	Mass
	Volume
	Temperature
	Data
)

// Name returns the lowercase name of d, such as "length".
func (d Dimension) Name() string {
	switch d {
	case Length:
		return "length"
	case Mass:
		return "mass"
	case Volume:
		return "volume"
	case Temperature:
		return "temperature"
	case Data:
		return "data"
	}
	return ""
}

// String returns d.Name().
func (d Dimension) String() string { return d.Name() }

// BaseID returns the id of the unit every value of d is converted through:
// "m", "kg", "m3", "K" or "bit".
func (d Dimension) BaseID() string {
	switch d {
	case Length:
		return "m"
	case Mass:
		return "kg"
	case Volume:
		return "m3"
	case Temperature:
		return "K"
	case Data:
		return "bit"
	}
	return ""
}

// Dimensions returns every dimension, in a fixed order.
func Dimensions() []Dimension {
	return []Dimension{Length, Mass, Volume, Temperature, Data}
}

// ParseDimension parses a dimension name, ignoring ASCII case ("length",
// "Mass", "data"). "distance" names Length, "weight" Mass, "temp"
// Temperature, and "size", "data-size" and "data-sizes" name Data. It fails
// with *UnknownDimensionError.
func ParseDimension(s string) (Dimension, error) {
	switch asciiLower(trimSpace(s)) {
	case "length", "distance":
		return Length, nil
	case "mass", "weight":
		return Mass, nil
	case "volume":
		return Volume, nil
	case "temperature", "temp":
		return Temperature, nil
	case "data", "size", "data-size", "data-sizes":
		return Data, nil
	}
	return 0, &UnknownDimensionError{Input: s}
}

// A Unit is a unit of measure.
//
// A value v in this unit equals v × Factor() + Offset() in the dimension's
// base unit (see Dimension.BaseID). Only temperatures have a non-zero offset.
type Unit struct {
	// ID is the canonical id, such as "km", "us-gal" or "KiB". Lookup(ID)
	// always finds the unit.
	ID string
	// Symbol is printed after a formatted value, such as "km", "US gal" or "°C".
	Symbol string
	// Name is the singular English name, such as "kilometre".
	Name      string
	Dimension Dimension
	// System says where the definition comes from: "SI", "metric",
	// "international", "US customary", "imperial" or "IEC".
	System string
	// Symbols are spellings matched exactly, case included ("km", "MB", "Mb").
	Symbols []string
	// Names are lowercase spellings matched ignoring ASCII case ("kilometre").
	Names []string
	// Family names the ladder BestUnit picks from; empty for none.
	Family string

	num, den       int64
	offNum, offDen int64
}

// Factor returns the exact multiplier from u to its dimension's base unit.
func (u Unit) Factor() *big.Rat { return big.NewRat(u.num, u.den) }

// Offset returns the exact offset added after Factor when converting to the
// base unit (zero except for Celsius and Fahrenheit).
func (u Unit) Offset() *big.Rat {
	if u.offDen == 0 {
		return new(big.Rat)
	}
	return big.NewRat(u.offNum, u.offDen)
}

// UnknownUnitError reports that no unit has the spelling Input.
type UnknownUnitError struct {
	Input string
}

func (e *UnknownUnitError) Error() string {
	return "unknown unit \"" + e.Input + "\" (run `units list` to see supported units)"
}

// AmbiguousUnitError reports a spelling that could mean more than one unit, or
// that names a unit only with different case.
type AmbiguousUnitError struct {
	Input string
	// Choices are ids or symbols to write instead.
	Choices []string
}

func (e *AmbiguousUnitError) Error() string {
	return "ambiguous unit \"" + e.Input + "\": write " + strings.Join(e.Choices, " or ")
}

// DimensionMismatchError reports two units of different dimensions, such as
// kg and m.
type DimensionMismatchError struct {
	From, To                   string
	FromDimension, ToDimension Dimension
}

func (e *DimensionMismatchError) Error() string {
	return "cannot convert " + e.From + " (" + e.FromDimension.Name() + ") to " + e.To + " (" + e.ToDimension.Name() + ")"
}

// InvalidNumberError reports text that is not a number ParseValue accepts.
type InvalidNumberError struct {
	Input string
}

func (e *InvalidNumberError) Error() string {
	return "invalid number \"" + e.Input + "\""
}

// UnknownDimensionError reports that no dimension has the name Input.
type UnknownDimensionError struct {
	Input string
}

func (e *UnknownDimensionError) Error() string {
	return "unknown dimension \"" + e.Input + "\" (use length, mass, volume, temperature or data)"
}

// asciiLower lowers ASCII letters only, so spellings such as the Kelvin sign
// (U+212A) are not folded to "k".
func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}

// trimSpace removes leading and trailing spaces, tabs, line feeds, carriage
// returns and form feeds, the ASCII whitespace the Blood version trims.
func trimSpace(s string) string {
	return strings.Trim(s, " \t\n\r\f")
}
