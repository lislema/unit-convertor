package engine

import (
	"errors"
)

// Convert performs unit conversion between the specified units.
// It handles regular linear conversions as well as special cases like temperature.
func Convert(from string, to string, value float64) (float64, error) {

	fromUnit, ok := Units[from]
	if !ok {
		return 0, errors.New("unknown source unit")
	}

	toUnit, ok := Units[to]
	if !ok {
		return 0, errors.New("unknown target unit")
	}

	// Temperature special case
	if fromUnit.Dim.Theta == 1 {

		if toUnit.Dim.Theta != 1 {
			return 0, errors.New("incompatible dimensions")
		}

		var kelvin float64

		switch from {

		case "celsius":
			kelvin = value + 273.15

		case "fahrenheit":
			kelvin = (value-32)*5/9 + 273.15

		case "kelvin":
			kelvin = value

		case "rankine":
			kelvin = value * 5 / 9

		default:
			return 0, errors.New("unsupported temperature unit")
		}

		switch to {

		case "celsius":
			return kelvin - 273.15, nil

		case "fahrenheit":
			return (kelvin-273.15)*9/5 + 32, nil

		case "kelvin":
			return kelvin, nil

		case "rankine":
			return kelvin * 9 / 5, nil

		default:
			return 0, errors.New("unsupported temperature unit")
		}
	}

	if !SameDimension(fromUnit.Dim, toUnit.Dim) {
		return 0, errors.New("incompatible dimensions")
	}

	base := value * fromUnit.Factor
	result := base / toUnit.Factor

	return result, nil
}
