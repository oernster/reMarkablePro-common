// Package figures holds numbers as their sources write them: digits and where
// the point goes, so that nothing is rounded and no digit is added on the way
// from a source to the page (NFR-DIGITS-001).
package figures

import (
	"errors"
	"strconv"
	"strings"
)

// ErrNumber is text that is no number.
var ErrNumber = errors.New("not a number")

// Minus is the sign a figure below nothing is written with.
const Minus = "−"

const (
	ten       = 10
	bits      = 64
	thousands = 3 // digits between commas
	// most is how many digits are held: more than any source gives.
	most = 18
)

// Decimal is Digits over ten to the Places: 1.50 is 150 with 2 places and
// 1.5E+6, whose last three noughts nobody measured, is 15 with −5.
type Decimal struct {
	Digits int64
	Places int
}

// Parse reads a number with an optional power of ten after an E. Commas and
// spaces between its digits are left out.
func Parse(s string) (Decimal, error) {
	s = strings.NewReplacer(",", "", " ", "", Minus, "-").Replace(strings.TrimSpace(s))
	s, power, raised := strings.Cut(s, "E")
	var d Decimal
	if raised {
		p, err := strconv.Atoi(power)
		if err != nil {
			return Decimal{}, ErrNumber
		}
		d.Places = -p
	}
	whole, part, _ := strings.Cut(s, ".")
	digits, err := strconv.ParseInt(whole+part, ten, bits)
	if err != nil || len(whole)+len(part) > most {
		return Decimal{}, ErrNumber
	}
	d.Digits, d.Places = digits, d.Places+len(part)
	return d, nil
}

// Shift is d times ten to the power n.
func (d Decimal) Shift(n int) Decimal { return Decimal{Digits: d.Digits, Places: d.Places - n} }

// Float is d as a number to work with.
func (d Decimal) Float() float64 {
	// Read from its digits, so that it is the nearest there is to them.
	f, _ := strconv.ParseFloat(strconv.FormatInt(d.Digits, ten)+"e"+strconv.Itoa(-d.Places), bits)
	return f
}

// Count is how many digits d is given to.
func (d Decimal) Count() int { return len(strconv.FormatInt(abs(d.Digits), ten)) }

// Power is the power of ten of its first digit: 3 for 5,700.
func (d Decimal) Power() int { return d.Count() - 1 - d.Places }

// Times is d taken n times over m, to as many digits as d has and two at least,
// with no nought behind its point that d does not have.
func (d Decimal) Times(n, m int64) Decimal {
	const least = 2
	return Near(d.Float()*float64(n)/float64(m), max(least, d.Count())).bare(d.Places)
}

// bare is d with no nought at its end past so many places behind the point.
func (d Decimal) bare(places int) Decimal {
	for d.Places > max(0, places) && d.Digits%ten == 0 {
		d = Decimal{Digits: d.Digits / ten, Places: d.Places - 1}
	}
	return d
}

// Plain is v to at most so many digits with no nought at the end of a fraction,
// as a source writes a round figure.
func Plain(v float64, digits int) Decimal { return Near(v, digits).bare(0) }

// Plus is the sum of two, to the last place of either.
func (d Decimal) Plus(e Decimal) Decimal {
	for d.Places < e.Places {
		d = Decimal{Digits: d.Digits * ten, Places: d.Places + 1}
	}
	for e.Places < d.Places {
		e = Decimal{Digits: e.Digits * ten, Places: e.Places + 1}
	}
	return Decimal{Digits: d.Digits + e.Digits, Places: d.Places}
}

// Less is d with e taken off.
func (d Decimal) Less(e Decimal) Decimal { return d.Plus(Decimal{Digits: -e.Digits, Places: e.Places}) }

// Near is v to so many digits.
func Near(v float64, digits int) Decimal {
	if v == 0 {
		return Decimal{}
	}
	mantissa, power, _ := strings.Cut(strconv.FormatFloat(v, 'e', max(0, digits-1), bits), "e")
	d, _ := Parse(mantissa + "E" + power)
	return d
}

// Round is d to at most so many digits. It is rounded once, from all of its digits: one
// digit after another would take 2.8846 up to 2.89.
func (d Decimal) Round(digits int) Decimal {
	for d.Count() > digits { // a second time only where nines ran over, as 99.96 does
		step := int64(1)
		for range d.Count() - digits {
			step *= ten
		}
		up := step / 2
		if d.Digits < 0 {
			up = -up
		}
		d = Decimal{Digits: (d.Digits + up) / step, Places: d.Places - (d.Count() - digits)}
	}
	return d
}

// String is d with commas between its thousands.
func (d Decimal) String() string {
	digits := strconv.FormatInt(abs(d.Digits), ten)
	if d.Places < 0 && d.Digits != 0 {
		digits += strings.Repeat("0", -d.Places)
	}
	part := ""
	if d.Places > 0 {
		if short := d.Places + 1 - len(digits); short > 0 {
			digits = strings.Repeat("0", short) + digits
		}
		cut := len(digits) - d.Places
		digits, part = digits[:cut], "."+digits[cut:]
	}
	for at := len(digits) - thousands; at > 0; at -= thousands {
		digits = digits[:at] + "," + digits[at:]
	}
	if d.Digits < 0 {
		digits = Minus + digits
	}
	return digits + part
}

// raised are the figures as powers, by their place from 0.
var raised = []rune("⁰¹²³⁴⁵⁶⁷⁸⁹")

// Raise is s with its figures and signs written as powers.
func Raise(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9':
			return raised[r-'0']
		case r == '-' || string(r) == Minus:
			return '⁻'
		case r == '+':
			return '⁺'
		}
		return r
	}, s)
}

// Lowered is s with its raised figures and signs back on the line.
func Lowered(s string) string {
	return strings.Map(func(r rune) rune { r, _ = Standing(r); return r }, s)
}

// OnLine is s with its lowered figures, as of a formula, on the line.
func OnLine(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '₀' && r <= '₉' {
			return '0' + r - '₀'
		}
		return r
	}, s)
}

// Standing is the rune a raised one stands for; false for one not raised.
func Standing(r rune) (rune, bool) {
	switch r {
	case '⁻':
		return []rune(Minus)[0], true
	case '⁺':
		return '+', true
	}
	for i, up := range raised {
		if r == up {
			return rune('0' + i), true
		}
	}
	return r, false
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
