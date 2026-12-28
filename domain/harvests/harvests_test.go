package harvests

import "testing"

// A figure of a year has the word for its flag; a year that is not there is
// not known, which is not the same as nothing grown.
func TestAYear(t *testing.T) {
	t.Parallel()
	s := Series{Years: []int{2022, 2024}, Values: []float64{5, 0}, Flags: "AE"}
	if f, ok := s.In(2022); !ok || f != (Figure{Value: 5, Flag: Official}) {
		t.Errorf("2022 is %+v, %v", f, ok)
	}
	if _, ok := s.In(2023); ok {
		t.Error("2023 is known")
	}
	for f, want := range map[Flag]string{Official: "official", Estimated: "estimated", WorkedOut: "worked out by FAO", Elsewhere: "from another body", 'Z': ""} {
		if got := f.Said(); got != want {
			t.Errorf("%c is %q", f, got)
		}
	}
	for what, bad := range map[string]Series{
		"no value": {Years: []int{1}, Flags: "A"}, "no flag": {Years: []int{1}, Values: []float64{1}}, "a strange flag": {Years: []int{1}, Values: []float64{1}, Flags: "Z"}, "out of order": {Years: []int{2, 1}, Values: []float64{1, 1}, Flags: "AA"},
	} {
		if bad.Holds() {
			t.Errorf("%s holds", what)
		}
	}
	if !s.Holds() || !(Series{}).Holds() {
		t.Error("a good series does not hold")
	}
}
