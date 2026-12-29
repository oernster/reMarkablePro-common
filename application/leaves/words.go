package leaves

import (
	"strings"
	"unicode/utf8"

	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/figures"
)

// A result is rounded once, from as many digits as a float is sure of to at most four.
const (
	sureDigits = 12
	mostDigits = 4
)

// Num is a result as a page writes it: at most four digits with no nought at the end of a fraction.
func Num(v float64) string { return Digits(v, mostDigits) }

// Digits is Num with another number of digits at the most.
func Digits(v float64, most int) string {
	return plain(figures.Near(v, sureDigits).Round(most).Float())
}

// Exact is a value with all its digits, for one that is set and not worked out.
func Exact(v float64) string { return plain(v) }

func plain(v float64) string { return figures.Plain(v, sureDigits).String() }

// Setting is a dial of a rack as a page shows it: its limits are under how it stands and the arrow at a
// limit does nothing. said writes a value with its unit.
func (r Reckoner) Setting(name, label string, said func(float64) string) Setting {
	dial, at := r.Rack[name], r.Rack.At(r.Set, name)
	out := Setting{
		Label: label, Value: said(dial.In(at)), Limits: said(dial.In(dial.Least)) + " to " + said(dial.In(dial.Most)),
		Less: Turn(-1, name), More: Turn(1, name),
	}
	if at == dial.Least {
		out.Less = Act{}
	}
	if at == dial.Most {
		out.More = Act{}
	}
	return out
}

// Reckoner is the dials of a page as they stand.
type Reckoner struct {
	Rack dials.Rack
	Set  dials.Set
}

// In is how a dial stands, in its unit; At in its steps.
func (r Reckoner) In(name string) float64 { return r.Rack.In(r.Set, name) }
func (r Reckoner) At(name string) int     { return r.Rack.At(r.Set, name) }

// With writes a value with a unit after it.
func With(unit string) func(float64) string {
	return func(v float64) string { return strings.TrimSpace(Exact(v) + " " + unit) }
}

// Joined is some things as a sentence lists them: a, b and c.
func Joined(of []string) string {
	if len(of) < 2 {
		return strings.Join(of, "")
	}
	last := len(of) - 1
	return strings.Join(of[:last], ", ") + " and " + of[last]
}

// Capital is some words begun with a large letter, whatever letter it is; none for none.
func Capital(s string) string {
	first, wide := utf8.DecodeRuneInString(s)
	if wide == 0 {
		return s
	}
	return strings.ToUpper(string(first)) + s[wide:]
}
