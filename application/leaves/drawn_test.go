package leaves_test

import (
	"math"
	"slices"
	"strings"
	"testing"

	. "remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/testkit/leafkit/sample"
)

// room is one where every letter is half as wide as it is tall.
func room(w, h float64) Room {
	return Room{W: w, H: h, Width: func(words string, px int, _ Looks) float64 { return float64(len(words)*px) / 2 }}
}

func texts(of []Mark) (out []string) {
	for _, m := range of {
		if t, is := m.(Text); is {
			out = append(out, t.Words)
		}
	}
	return out
}

func count[M Mark](of []Mark) (n int) {
	for _, m := range of {
		if _, is := m.(M); is {
			n++
		}
	}
	return n
}

// Every page of the sample can be drawn in a wide room and in a tall one; a view it has not is none.
func TestEveryDrawingOfTheSample(t *testing.T) {
	t.Parallel()
	var drawn int
	var all func([]Block)
	all = func(of []Block) {
		for _, b := range of {
			switch b := b.(type) {
			case Draw:
				if marks := b.What(room(900, 500)); len(marks) == 0 {
					t.Error("a drawing is empty")
				}
				drawn++
			case Split:
				for _, p := range b.Parts {
					all(p.Blocks)
				}
			}
		}
	}
	for s := range len(sample.Book{}.Subjects()) {
		for _, view := range []string{"", sample.Told, sample.Shown, sample.Timeline, sample.World} {
			if l, has := (sample.Book{}).Leaf(At(Subject(s+1), view, ""), nil); has {
				all(l.Tall)
			}
		}
	}
	if drawn < 8 {
		t.Errorf("only %d drawings were drawn", drawn)
	}
	if _, has := (sample.Book{}).Leaf(At(sample.Charts, "none", ""), nil); has {
		t.Error("there is a page that is not there")
	}
}

func TestNumbers(t *testing.T) {
	t.Parallel()
	for v, want := range map[float64]string{106.69 + .004: "106.7", 1125: "1,125", .1 + .2: "0.3", 0: "0", 77.99999999999999: "78"} {
		if got := Num(v); got != want {
			t.Errorf("%v is %q, not %q", v, got, want)
		}
	}
	if Digits(1234.56, 2) != "1,200" || Exact(1234.56) != "1,234.56" || With("g")(2) != "2 g" || With("")(2) != "2" {
		t.Error("a value is not written as it is asked for")
	}
	if Joined(nil) != "" || Joined([]string{"a"}) != "a" || Joined([]string{"a", "b", "c"}) != "a, b and c" {
		t.Error("a list is not joined")
	}
}

// The arrow at a limit does nothing.
func TestASettingAtItsLimits(t *testing.T) {
	t.Parallel()
	at := func(v int) Setting {
		return Reckoner{Rack: dials.Rack{"m": {Least: 1, First: 2, Most: 3, Per: 1}}, Set: dials.Set{"m": v}}.Setting("m", "Mass", With("g"))
	}
	if s := at(2); !s.Less.Does() || !s.More.Does() || s.Value != "2 g" || s.Limits != "1 g to 3 g" {
		t.Errorf("between its limits it is %+v", s)
	}
	if at(1).Less.Does() || !at(1).More.Does() || at(3).More.Does() || !at(3).Less.Does() {
		t.Error("an arrow goes past a limit")
	}
}

func TestThePagesOfAList(t *testing.T) {
	t.Parallel()
	for from, want := range map[int]Part{0: {0, 10, 0, 3}, 15: {10, 20, 1, 3}, 99: {20, 25, 2, 3}, -5: {0, 10, 0, 3}} {
		if got := PartOf(25, 10, from); got != want {
			t.Errorf("from %d it is %+v", from, got)
		}
	}
	if got := PartOf(0, 10, 0); got.Pages != 1 || got.To != 0 {
		t.Errorf("an empty list is %+v", got)
	}
}

// A round value holds what it is for and has whole parts.
func TestARoundTop(t *testing.T) {
	t.Parallel()
	for _, v := range []float64{.003, 1, 1.2, 2, 2.5, 33, 4.1, 58, 799, 9500} {
		top, parts := Nice(v)
		if top < v*.9999 || top > v*2.01 || parts < 2 || len(Ticks(top, parts)) != parts+1 {
			t.Errorf("the top for %v is %v in %d", v, top, parts)
		}
	}
	if top, _ := Nice(9.5); top != 10 {
		t.Errorf("the top for 9.5 is %v", top)
	}
}

// A chart puts its ends at its corners and leaves out of a curve what is off it.
func TestAChart(t *testing.T) {
	t.Parallel()
	marks := Charted(Axes{X: [2]float64{0, 10}, Y: [2]float64{0, 100}, XTicks: []float64{10}, YTicks: []float64{100}, Left: 100}, func(c Chart, _ Room) []Mark {
		if low, high := c.At(0, 0), c.At(10, 100); low[0] != 100 || low[1] <= high[1] || high[0] <= low[0] {
			t.Errorf("the corners are at %v and %v", low, high)
		}
		if line := c.Line(10, func(x float64) float64 { return x * x * 2 }); len(line) != 8 {
			t.Errorf("%d places of the curve are on the chart", len(line))
		}
		return nil
	})(room(600, 400))
	if got := texts(marks); !slices.Equal(got, []string{"100", "10"}) {
		t.Errorf("the axes say %q", got)
	}
}

// Years with nothing in them have no bar.
func TestTheYearsOfASeries(t *testing.T) {
	t.Parallel()
	draw := Years([]Year{{Year: 2000, Value: 0}, {Year: 2001, Value: 5, Estimate: true}, {Year: 2002, Value: 9}}, Red, 2000, 2002)
	boxes := 0
	for _, m := range draw(room(600, 400)) {
		if p, is := m.(Poly); is && p.Fill != nil {
			boxes++
		}
	}
	if boxes != 2 {
		t.Errorf("%d years have a bar", boxes)
	}
}

// Names keep apart from one another between the top and the foot, whatever their places.
func TestNamesKeepApart(t *testing.T) {
	t.Parallel()
	labels := []Label{{Words: "a", To: [2]float64{300, 390}}, {Words: "b", To: [2]float64{300, 390}}, {Words: "c d e f g h i j k l m n o p", To: [2]float64{300, 0}}, {Words: "x", Right: true, To: [2]float64{300, 200}}}
	var at []float64
	marks := Named(room(800, 400), labels, 0, 400, 200)
	for _, m := range marks {
		if d, is := m.(Disc); is && d.R > 20 && d.X < 400 {
			at = append(at, d.Y)
		}
	}
	if len(at) != 3 || at[1]-at[0] < 54 || at[2]-at[1] < 54 || at[2] > 400 {
		t.Errorf("the numbers stand at %v", at)
	}
	if got := strings.Join(texts(marks), " "); !strings.Contains(got, "c d e") {
		t.Errorf("the names are %q", got)
	}
}

// Marks with no room beside one another are one with their number; a tap on it opens its first.
func TestALineOfTime(t *testing.T) {
	t.Parallel()
	first, other := To(thing("1")), To(thing("2"))
	line := Timeline{Pace: dates.Pace{{From: -100, To: 900, Step: 100, Share: 50}, {From: 900, To: 1000, Step: 50, Share: 50}}, Marked: []int{950, 1000}, Left: 200,
		Bands: []Band{{Name: "One", Of: []Dated{{Year: -100, Act: first}, {Year: -99, Act: other}, {Year: -98, Act: other, Listed: true}, {Year: 1000, Act: other}}}}}
	marks := line.Draw(room(1200, 500))
	var taps []Tap
	for _, m := range marks {
		if tap, is := m.(Tap); is {
			taps = append(taps, tap)
		}
	}
	if len(taps) != 2 || taps[0].Act.Link != first.Link {
		t.Errorf("the taps are %+v", taps)
	}
	if got := texts(marks); !slices.Contains(got, "3") || !slices.Contains(got, "100 BC") || !slices.Contains(got, "950") {
		t.Errorf("the line says %q", got)
	}
}

// A name of two lines stands on one where its band has no room for both.
func TestALowBandHasItsNameOnOneLine(t *testing.T) {
	t.Parallel()
	const name = "Caribbean, Mexico and what lies about them"
	line := Timeline{Pace: dates.Pace{{From: 0, To: 100, Step: 50, Share: 100}}, Left: 300, Bands: []Band{{Name: name}, {Name: name}}}
	for high, whole := range map[float64]bool{200: true, 500: false} {
		if got := slices.Contains(texts(line.Draw(room(1200, high))), name); got != whole {
			t.Errorf("%v high, the name is on one line: %v", high, got)
		}
	}
}

// However close moments are, no tap lies over another.
func TestTapsOnALineOfTimeStandApart(t *testing.T) {
	t.Parallel()
	const apart, years = 23, 1000
	of := []Dated{{Year: 0}, {Year: 1}}
	for y := apart; y <= years; y += apart {
		of = append(of, Dated{Year: y})
	}
	of = append(of, Dated{Year: years - 1}, Dated{Year: years})
	line := Timeline{Pace: dates.Pace{{From: 0, To: years, Step: 100, Share: 100}}, Bands: []Band{{Name: "One", Of: of}}}
	end := math.Inf(-1)
	for _, m := range line.Draw(room(1200, 300)) {
		if tap, is := m.(Tap); is {
			if tap.X < end || tap.W <= 0 {
				t.Errorf("the tap at %v, %v wide, lies over the one before it, which ends at %v", tap.X, tap.W, end)
			}
			end = tap.X + tap.W
		}
	}
}

// A mark of every kind can be moved; a photograph beside others is as tall as they are.
func TestMarksAreMoved(t *testing.T) {
	t.Parallel()
	of := []Mark{Line(0, 0, 1, 1, 2, ""), Disc{}, Text{}, Photo{}, Tap{}, Lands{}}
	moved := Shifted(of, 5, 7)
	if p := moved[0].(Poly).At[1]; len(moved) != len(of) || p != [2]float64{6, 8} || moved[1].(Disc).X != 5 || moved[5].(Lands).Y != 7 || of[0].(Poly).At[1] != [2]float64{1, 1} {
		t.Errorf("they are moved to %+v", moved)
	}
	beside := Beside(sample.Shot, sample.Shot)(room(1000, 200))
	if (Picture{}).Has() || !sample.Shot.Has() {
		t.Error("no picture is one")
	}
	if count[Photo](beside) != 2 || math.Abs(beside[0].(Photo).H-beside[1].(Photo).H) > 1e-9 {
		t.Errorf("they stand at %+v", beside)
	}
}
