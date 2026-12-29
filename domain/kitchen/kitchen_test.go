package kitchen

import (
	"math"
	"slices"
	"testing"

	"remarkablepro-common/domain/almanac"
)

const near = 1e-9

func same(a, b float64) bool { return math.Abs(a-b) < near }

// An amount grows in the unit it is printed in; what has no number stays as it is.
func TestAnAmountIsMadeMoreOrLess(t *testing.T) {
	t.Parallel()
	half, more, twice := Times{1, 2}, Times{3, 2}, Times{2, 1}
	for _, c := range []struct {
		printed string
		by      Times
		want    string
		made    bool
	}{
		{"2 cups of sugar", more, "3 cups of sugar", true},
		{"1 cup of milk", more, "1½ cups of milk", true},
		{"2 cups sugar", half, "1 cup sugar", true},
		{"½ teaspoon salt", more, "¾ teaspoon salt", true},
		{"⅛ cake chocolate", more, "3/16 cake chocolate", true},
		{"1 1/2 cups sugar", twice, "3 cups sugar", true},
		{"2-1/2 cups sugar", twice, "5 cups sugar", true},
		{"1½ cups sugar", twice, "3 cups sugar", true},
		{"3/4 cup butter", twice, "1½ cups butter", true},
		{"1/4 cup (60 ml) cream", twice, "½ cup (120 ml) cream", true},
		{"1 pound (16 ounces) sugar", more, "1½ pounds (24 ounces) sugar", true},
		{"1 can (sweet) milk", twice, "2 cans (sweet) milk", true},
		{"1 cup (2 parts) milk", twice, "2 cups (2 parts) milk", true},
		{"1 cup (300 g / 11 oz) peanut butter", more, "1½ cups (450 g / 16½ oz) peanut butter", true},
		{"1 cup (320 g/11 oz) peanut butter", twice, "2 cups (640 g/22 oz) peanut butter", true},
		{"1 Tbsp (15 ml / 14 g / 0.49 oz) sugar OR 1 tsp (5 ml / 0.17 oz) vanilla", twice, "2 tbsp (30 ml / 28 g / 0.98 oz) sugar OR 2 tsp (10 ml / 0.34 oz) vanilla", true},
		{"⅛ cup + 1 tsp (30 ml + 1 tsp) syrup", twice, "¼ cup + 2 tsp (60 ml + 2 tsp) syrup", true},
		{"6 imperial tablespoons (7.2 US tablespoons / 108 ml) cream (48% fat)", half, "3 imperial tablespoons (3.6 US tablespoons / 54 ml) cream (48% fat)", true},
		{"1½ fluid oz (70 ml) cream", twice, "3 fluid oz (140 ml) cream", true},
		{"250 ml (1 cup) cream", twice, "500 ml (2 cups) cream", true},
		{"1 cup (3/4 pound) sugar", twice, "2 cups (1½ pounds) sugar", true},
		{"½ cup (125 ml) hot water (about 115°F / 46.1°C)", twice, "1 cup (250 ml) hot water (about 115°F / 46.1°C)", true},
		{"1 cup (100 g or 2 parts) nuts", twice, "2 cups nuts", true},
		{"1 cup (100 g, sifted) flour", twice, "2 cups flour", true},
		{"1 can (395 g) of milk", twice, "2 cans (395 g) of milk", true},
		{"2 jars (7 oz / 200 g) creme", twice, "4 jars (7 oz / 200 g) creme", true},
		{"½ bar (50 g / 1.8 oz) chocolate", twice, "1 bar chocolate", true},
		{"2 ea. (60 g) egg whites", twice, "4 ea. egg whites", true},
		{"1 cup milk or 2 apples", twice, "2 cups milk or 2 apples", true},
		{"4\u20135 tablespoons malt", twice, "8 to 10 tablespoons malt", true},
		{"one pound of sugar", twice, "2 pounds of sugar", true},
		{"Two and a half cups of sugar", twice, "5 cups of sugar", true},
		{"one-half cup of sugar", twice, "1 cup of sugar", true},
		{"two-thirds cup of milk", half, "⅓ cup of milk", true},
		{"half a cup of milk", twice, "1 cup of milk", true},
		{"4 or 5 drops of oil", twice, "8 or 10 drops of oil", true},
		{"2-3 cups water", twice, "4 to 6 cups water", true},
		{"about 3 eggs", twice, "about 6 eggs", true},
		{"250 g of butter", more, "375 g of butter", true},
		{"12.5 g salt", half, "6.25 g salt", true},
		{"3 apples", twice, "6 apples", true},
		{"1/0 cup salt", twice, "0 cup salt", true},
		{"butter the size of a walnut", more, "butter the size of a walnut", false},
	} {
		if got, made := Made(c.printed, c.by); got != c.want || made != c.made || Counts(c.printed) != made {
			t.Errorf("%q %s times over is %q, %v, not %q", c.printed, c.by, got, made, c.want)
		}
	}
	if got := Batches[1].String(); got != "1½" {
		t.Errorf("a batch and a half is %q", got)
	}
}

// The parts keep their shares whatever is wanted; what weighs nothing stays so.
func TestABatchByWeight(t *testing.T) {
	t.Parallel()
	if got := Scaled([]float64{200, 100}, 750); !slices.EqualFunc(got, []float64{500, 250}, same) {
		t.Errorf("200 g and 100 g made 750 g are %v", got)
	}
	if got := Scaled([]float64{0, 0}, 750); !slices.Equal(got, []float64{0, 0}) {
		t.Errorf("nothing made 750 g is %v", got)
	}
}

// A figure that is missing is not known, never none; all of it comes to a hundred.
func TestWhatAMixHolds(t *testing.T) {
	t.Parallel()
	sugar := &almanac.Food{Holds: map[string]float64{"sugars": 100, "fat": 0}}
	butter := &almanac.Food{Holds: map[string]float64{"sugars": 0, "fat": 80}}
	cream := &almanac.Food{Holds: map[string]float64{"fat": 40}}
	of := Mix([]Part{{sugar, 200}, {butter, 100}, {cream, 100}}, []string{"sugars", "fat"})
	if !same(of.Of[0], 50) || !same(of.Of[1], 30) || !same(of.Rest, 5) || !same(of.Unknown, 15) || !same(of.All, 400) {
		t.Errorf("the mix holds %+v", of)
	}
	if none := Mix([]Part{{sugar, 0}}, []string{"sugars"}); none.All != 0 || none.Of[0] != 0 || none.Rest != 0 {
		t.Errorf("nothing holds %+v", none)
	}
}

func TestTheScalesOfTemperature(t *testing.T) {
	t.Parallel()
	if f, k := Fahrenheit(114), Kelvin(114); !same(f, 237.2) || !same(k, 387.15) || !same(Celsius(f), 114) {
		t.Errorf("114 °C is %v °F and %v K", f, k)
	}
	want := []string{"238 °F is 114 °C"}
	if got := Heat("Bake at 180 °C, 180°C or 180 degrees Celsius."); len(got) != 0 {
		t.Errorf("a heat in °C is told as one in °F: %q", got)
	}
	if got := Heat("Boil to 238 °F, that is 238 degrees."); !slices.Equal(got, want) {
		t.Errorf("the heat is %q", got)
	}
	if got := Heat("Preheat to 425 °F (220 °C) or 220C, never 220 °Celsius or 190°C."); !slices.Equal(got, []string{"425 °F is 218 °C"}) {
		t.Errorf("a heat that is printed in °C is taken for °F: %q", got)
	}
}
