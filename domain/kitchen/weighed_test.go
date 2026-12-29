package kitchen

import "testing"

// Only a line that begins with a weight has grams; any other stays as it is printed.
func TestALineThatIsWeighed(t *testing.T) {
	t.Parallel()
	for printed, want := range map[string][2]string{
		"500 g sugar": {"Sugar", "500"}, "1.5 kg of milk": {"Milk", "1500"}, "250g butter, melted": {"Butter, melted", "250"}, "30 grams salt": {"Salt", "30"},
		"2 cups sugar": {"2 cups sugar", ""}, "a pinch of salt": {"a pinch of salt", ""}, "500 g": {"500 g", ""}, "3 gallons milk": {"3 gallons milk", ""},
	} {
		if name, grams := Weighed(printed); name != want[0] || grams != want[1] {
			t.Errorf("%q is %q of %q", printed, grams, name)
		}
	}
}
