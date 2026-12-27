package units_test

import (
	"errors"
	"fmt"

	units "github.com/coreyhaines31/go-units"
)

func ExampleConvertText() {
	c, err := units.ConvertText("98.6", "F", "C")
	if err != nil {
		panic(err)
	}
	celsius, _ := units.Lookup("C")
	fmt.Println(units.FormatTrimmed(c, celsius, 2))
	// Output: 37 °C
}

func ExampleConvert() {
	km, _ := units.ParseValue("10")
	mi, err := units.Convert(km, "kilometres", "mi")
	if err != nil {
		panic(err)
	}
	mile, _ := units.Lookup("mi")
	fmt.Println(mi.RatString())
	fmt.Println(units.Format(mi, mile, 3))
	// Output:
	// 78125/12573
	// 6.214 mi
}

func ExampleFormatBest() {
	mib, _ := units.Lookup("MiB")
	v, _ := units.ParseValue("1536")
	fmt.Println(units.FormatBest(v, mib, 2))
	// Output: 1.5 GiB
}

func ExampleDimensionMismatchError() {
	_, err := units.ConvertText("1", "kg", "m")
	var mismatch *units.DimensionMismatchError
	if errors.As(err, &mismatch) {
		fmt.Println(mismatch.FromDimension, mismatch.ToDimension)
		fmt.Println(err)
	}
	// Output:
	// mass length
	// cannot convert kg (mass) to m (length)
}
