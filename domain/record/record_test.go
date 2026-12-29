package record

import (
	"math"
	"slices"
	"testing"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
)

var (
	day     = dates.Date{Year: 2026, Month: 12, Day: 24}
	name    = Field{ID: "name", Name: "Its name"}
	pan     = Field{ID: "pan", Name: "Pan", Kind: Short}
	beaten  = Field{ID: "beaten", Name: "Beaten for", Kind: Figure, Unit: " minutes", Most: 60}
	grain   = Field{ID: "grain", Name: "Grain", Kind: Choice, Names: []string{"smooth", "sandy"}, Outcome: true}
	made    = Field{ID: "made", Name: "Made on", Kind: Day}
	fields  = []Field{name, pan, beaten, grain, made}
	fudge   = Entry{No: 1, Sort: "batch", Day: day}.Writing("name", ink.Words{Typed: "Fudge"}).With("pan", "steel").With("beaten", "9").With("grain", "smooth")
	byHand  = ink.Words{Strokes: []ink.Stroke{ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: 1, Y: 1, W: 2}})}}
	another = ink.Words{Strokes: []ink.Stroke{ink.Drawn(ink.Ballpoint, ink.Black, []ink.Point{{X: 1, Y: 9, W: 2}})}}
)

// A change answers another entry and leaves the one it was made from as it was.
func TestAnEntryIsNeverChangedInPlace(t *testing.T) {
	t.Parallel()
	e := fudge.Marked("berry").Holding(0, Ingredient{Name: "Sugar"}).Logged(Reading{3, 62}).Linked("recipe", 4)
	e.Writing("name", ink.Words{Typed: "Other"})
	e.With("pan", "")
	e.Marked("berry").Marked("citrus")
	e.Marked("nut")
	e.Holding(0, Ingredient{Name: "Salt"})
	e.Logged(Reading{3, 99})
	e.Linked("recipe", 0)
	e.Unpriced()
	if e.Words["name"].Typed != "Fudge" || e.Facts["pan"] != "steel" || !slices.Equal(e.Marks, []string{"berry"}) || e.Lines[0].Name != "Sugar" || e.Log[0].Celsius != 62 || e.Refs["recipe"] != 4 {
		t.Errorf("the entry is now %+v", e)
	}
	if n := e.Numbered(7); n.Number() != 7 || n.On() != day || e.No != 1 {
		t.Errorf("numbered it is %+v", n)
	}
}

// What is taken back is gone; an entry with none left is blank.
func TestWhatIsTakenBack(t *testing.T) {
	t.Parallel()
	e := Entry{No: 1, Sort: "batch", Day: day}
	if !e.Blank() || e.Rated(3).Blank() || e.With("pan", "steel").Blank() {
		t.Error("what is blank is told wrongly")
	}
	back := e.With("pan", "steel").With("pan", "").Marked("berry").Marked("berry").Writing("name", byHand).Writing("name", ink.Words{}).
		Holding(0, Ingredient{Name: "Sugar"}).Holding(0, Ingredient{}).Holding(3, Ingredient{})
	if !back.Blank() {
		t.Errorf("there is still %+v", back)
	}
}

// An entry that nobody could have entered is not valid.
func TestWhatIsValid(t *testing.T) {
	t.Parallel()
	for what, e := range map[string]Entry{
		"no number": fudge.Numbered(0), "no sort": {No: 1, Day: day}, "no day": {No: 1, Sort: "batch"}, "too good": fudge.Rated(MostRating + 1), "too bad": fudge.Rated(-1),
	} {
		if e.Valid() {
			t.Errorf("%s is valid", what)
		}
	}
	if !fudge.Rated(MostRating).Valid() {
		t.Error("a good one is not")
	}
}

// A log is in the order of time; a minute has one temperature.
func TestALog(t *testing.T) {
	t.Parallel()
	e := fudge.Logged(Reading{9, 104}).Logged(Reading{3, 60}).Logged(Reading{6, 96}).Logged(Reading{3, 62})
	if want := []Reading{{3, 62}, {6, 96}, {9, 104}}; !slices.Equal(e.Log, want) {
		t.Errorf("the log is %v", e.Log)
	}
}

// Half a kilogram at 12.00 a kilogram adds 6.00; what has no price is named.
func TestWhatItCost(t *testing.T) {
	t.Parallel()
	e := fudge.Holding(0, Ingredient{Name: "Chocolate", Grams: "500", Price: "12"}).Holding(1, Ingredient{Name: "Cream", Grams: "150"}).Holding(2, Ingredient{Name: "A pinch of salt", Price: "2"})
	e = e.Holding(3, Ingredient{Name: "Butter", Grams: "50", Price: "9"})
	if c := e.Cost(); math.Abs(c.Sum-6.45) > 1e-9 || !slices.Equal(c.Missing, []string{"Cream", "A pinch of salt"}) || c.Whole() {
		t.Errorf("it cost %+v", c)
	}
	if w := e.Weight(); w.Sum != 700 || !slices.Equal(w.Missing, []string{"A pinch of salt"}) {
		t.Errorf("it weighs %+v", w)
	}
	if c := e.Unpriced().Cost(); c.Sum != 0 || len(c.Missing) != 4 {
		t.Errorf("without prices it cost %+v", c)
	}
	e = e.Holding(1, Ingredient{Name: "Milk", Grams: "100"})
	if e.Lines[1].Name != "Milk" || len(e.Lines) != 4 {
		t.Errorf("the ingredients are %+v", e.Lines)
	}
}

// A field says what was entered with its unit; nothing where nothing was.
func TestWhatAFieldSays(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		f    Field
		e    Entry
		want string
	}{
		{name, fudge, "Fudge"}, {pan, fudge, "steel"}, {beaten, fudge, "9 minutes"}, {beaten, fudge.With("beaten", "1"), "1 minute"},
		{beaten, Entry{}, ""}, {made, fudge, "24 December 2026"},
	} {
		if got := c.f.Of(c.e).Typed; got != c.want {
			t.Errorf("%s says %q, not %q", c.f.Name, got, c.want)
		}
	}
}

// A figure is kept as the number it is; one past the limits is not taken.
func TestAFigureIsTaken(t *testing.T) {
	t.Parallel()
	for typed, want := range map[string]string{"9": "9", "09.50": "9.5", "7.": "7", "60": "60"} {
		if got, ok := beaten.Takes(typed); !ok || got != want {
			t.Errorf("%q is taken as %q, %v", typed, got, ok)
		}
	}
	for _, typed := range []string{"", ".", "1.2.3", "61", "-1"} {
		if got, ok := beaten.Takes(typed); ok {
			t.Errorf("%q is taken as %q", typed, got)
		}
	}
	if got, _ := (Field{Kind: Figure, Most: 5000}).Takes("1140"); got != "1140" {
		t.Errorf("a thousand is kept as %q", got)
	}
}

// A batch made again starts without how the last one came out; the fields that differ are named.
func TestABatchAgain(t *testing.T) {
	t.Parallel()
	e := fudge.Holding(0, Ingredient{Name: "Sugar"}).Rated(4).Logged(Reading{3, 62})
	again := Again(e, fields)
	if again.No != 0 || again.Rating != 0 || again.Facts["grain"] != "" || len(again.Log) > 0 || again.Facts["pan"] != "steel" || len(again.Lines) != 1 || again.Words["name"].Typed != "Fudge" {
		t.Errorf("again it is %+v", again)
	}
	other := again.With("pan", "copper").Writing("name", byHand)
	var names []string
	for _, f := range Differs(e, other, fields) {
		names = append(names, f.ID)
	}
	if !slices.Equal(names, []string{"name", "pan", "grain"}) {
		t.Errorf("what differs is %v", names)
	}
	if n := len(Differs(other, other.Writing("name", another), fields)); n != 1 {
		t.Errorf("other handwriting differs in %d", n)
	}
}

// A figure is a number with an end.
func TestAFigureThatIsKnown(t *testing.T) {
	t.Parallel()
	for entered, want := range map[string]bool{"": false, "1.5": true, "inf": false, "NaN": false, "ten": false} {
		if _, known := Known(entered); known != want {
			t.Errorf("%q is known: %t", entered, known)
		}
	}
}

// Two that say the same are the same under any numbers; one word more makes them others.
func TestTheSameEntry(t *testing.T) {
	t.Parallel()
	if !fudge.Same(fudge.Numbered(9).Linked("recipe", 3)) {
		t.Error("another number makes it another")
	}
	for what, e := range map[string]Entry{"a word": fudge.Writing("name", byHand), "a fact": fudge.With("pan", ""), "a mark": fudge.Marked("berry"), "a rating": fudge.Rated(2)} {
		if fudge.Same(e) {
			t.Errorf("%s makes no difference", what)
		}
	}
}
