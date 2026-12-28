package kitchen

import "remarkablepro-common/domain/almanac"

// Part is a food with how much of it goes in, in grams.
type Part struct {
	Food  *almanac.Food
	Grams float64
}

// MadeUp is what a mix holds in 100 g of it: Of what was asked for, in that order; Rest is what foods with
// every figure hold besides; Unknown is what foods with a figure missing hold besides. All of it comes to
// 100. All is the weight of the mix; one that weighs nothing holds nothing.
type MadeUp struct {
	Of            []float64
	Rest, Unknown float64
	All           float64
}

const hundred = 100

// Mix is what some parts hold of what names names.
func Mix(parts []Part, names []string) MadeUp {
	out := MadeUp{Of: make([]float64, len(names))}
	for _, p := range parts {
		out.All += p.Grams
		over, sure := p.Grams, true
		for i, n := range names {
			has, known := p.Food.Holds[n]
			sure = sure && known
			out.Of[i] += p.Grams * has / hundred
			over -= p.Grams * has / hundred
		}
		if sure {
			out.Rest += over
		} else {
			out.Unknown += over
		}
	}
	if out.All <= 0 {
		return MadeUp{Of: make([]float64, len(names))}
	}
	share := hundred / out.All
	for i := range out.Of {
		out.Of[i] *= share
	}
	out.Rest *= share
	out.Unknown *= share
	return out
}

// The scales of temperature.
const (
	kelvinAt     = 273.15 // 0 °C in kelvin
	fahrenheitAt = 32     // 0 °C in °F
	fahrenheitBy = 1.8    // how many degrees of it one of Celsius is
)

// Fahrenheit is a temperature in °C on that scale, Kelvin in kelvin.
func Fahrenheit(c float64) float64 { return c*fahrenheitBy + fahrenheitAt }
func Kelvin(c float64) float64     { return c + kelvinAt }

// Celsius is a temperature in °F in °C.
func Celsius(f float64) float64 { return (f - fahrenheitAt) / fahrenheitBy }
