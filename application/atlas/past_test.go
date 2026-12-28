package atlas_test

import (
	"fmt"
	"slices"
	"testing"

	. "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/keyed"
)

// event is a moment of a small past.
type event struct {
	id, sort string
	regions  []string
	year     int
}

func aPast() Past[event] {
	return Past[event]{
		Of: keyed.New([]event{
			{"a", "made", []string{"Europe"}, 1000}, {"b", "sold", []string{"Asia"}, 1200}, {"c", "made", []string{"Europe", "Asia"}, 1400},
			{"d", "sold", []string{"Europe"}, 1600}, {"e", "made", []string{"Asia"}, 2050},
		}, func(e *event) string { return e.id }),
		Regions: []string{"Europe", "Asia"}, Sorts: []string{"made", "sold"},
		On: func(e *event) ([]string, string) { return e.regions, e.sort },
	}
}

func timesOf(p Past[event], at TimesAt) Times {
	return p.Times(at, dates.Pace{{From: 1000, To: 2000, Step: 100, Share: 100}}, func(n string) string { return "the " + n },
		func(e *event) Happened { return Happened{Year: e.year, Label: e.id} })
}

func labels(of Times) (out string) {
	for _, r := range of.Rows {
		out += r.Label
	}
	return out
}

// Everything stands under each of its lines; a line chosen lists its own and lets go when it is
// chosen again.
func TestThePastUnderItsLines(t *testing.T) {
	t.Parallel()
	p, at := aPast(), TimesAt{}
	of := timesOf(p, at)
	same(t, "all of them", labels(of), "abcde")
	same(t, "the lines", fmt.Sprint(of.Lines), "[{the Europe [1000 1400 1600] false} {the Asia [1200 1400 2050] false}]")
	same(t, "the end of the line", of.Pace[0].To, 2100)
	same(t, "one on two lines", fmt.Sprint(of.Rows[2].At, of.Rows[2].Line, of.Rows[2].Others), "2 0 [1]")
	p.Choose(&at, 1)
	same(t, "those of a line", labels(timesOf(p, at))+at.Chosen(), "bceAsia")
	same(t, "it is on", timesOf(p, at).Lines[1].On, true)
	p.Choose(&at, 1)
	same(t, "chosen again", labels(timesOf(p, at))+at.Chosen(), "abcde")
	at.LayOut(true)
	p.Choose(&at, 1)
	same(t, "those of a sort", labels(timesOf(p, at))+at.Chosen(), "bdsold")
	at.LayOut(false)
	same(t, "laid out anew", at, TimesAt{})
	same(t, "a past of nothing", len(timesOf(Past[event]{Of: keyed.New[event](nil, nil)}, TimesAt{}).Rows), 0)
}

// The list stays at the one it was at, else at the next that is listed, else at the last.
func TestTheListStaysAtItsDates(t *testing.T) {
	t.Parallel()
	p := aPast()
	for _, c := range []struct {
		stay   int
		region string
		row    int
	}{{0, "", 0}, {3, "", 3}, {1, "Europe", 1}, {3, "Asia", 2}, {4, "Europe", 2}} {
		at := TimesAt{Region: c.region}
		p.StayAt(&at, c.stay)
		same(t, fmt.Sprintf("%d in %q", c.stay, c.region), timesOf(p, at).Chosen, c.row)
	}
	same(t, "with none looked at", timesOf(p, TimesAt{}).Chosen, 0)
}

// The arrows go round those listed; from one that is not among them round all.
func TestSteppingInThePast(t *testing.T) {
	t.Parallel()
	p, at := aPast(), TimesAt{Region: "Asia", Moment: "e"}
	var went []string
	for _, n := range []int{1, -1, -1} {
		p.Step(&at, n)
		went = append(went, at.Moment)
	}
	same(t, "round those of Asia", slices.Equal(went, []string{"b", "e", "c"}), true)
	at.Moment = "d"
	p.Step(&at, 1)
	same(t, "from one of Europe alone", at.Moment, "e")
}

// A choice there is not goes; so does one of the other sort of line.
func TestMendingAChoice(t *testing.T) {
	t.Parallel()
	for at, want := range map[TimesAt]TimesAt{
		{Region: "Asia", Sort: "sold"}:                {Region: "Asia"},
		{Region: "Asia", Sort: "sold", ByEvent: true}: {Sort: "sold", ByEvent: true},
		{Region: "Atlantis"}:                          {},
		{Sort: "dreamt", ByEvent: true}:               {ByEvent: true},
	} {
		aPast().Mend(&at)
		same(t, "mended", at, want)
	}
}

func TestTheNearestMoments(t *testing.T) {
	t.Parallel()
	of := []Happened{{At: 0}, {At: 1}, {At: 2}, {At: 3}, {At: 5}}
	var got []int
	for _, h := range Nearest(of, 2) {
		got = append(got, h.At)
	}
	if want := []int{1, 3, 0, 5}; !slices.Equal(got, want) {
		t.Errorf("%v, not %v", got, want)
	}
	if of[2].At != 2 || len(of) != 5 {
		t.Error("the list itself has changed")
	}
}
