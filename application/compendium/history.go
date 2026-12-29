package compendium

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/told"
)

// The views of a history besides the line of time, which it opens on.
const (
	MomentView  = "moment"
	PlacesView  = "places"
	KindsView   = "kinds"
	PeopleView  = "people"
	PersonView  = "person"
	PatentsView = "patents"
	PatentView  = "patent"
)

// What the moments listed are of, before its name.
const (
	ofPlace = "place:"
	ofKind  = "kind:"
)

// OfKind is the line of time with the moments of one kind alone.
func (h *History) OfKind(kind string) leaves.Link {
	return leaves.Link{Subject: h.Subject, Place: leaves.Place{With: ofKind + kind}}
}

// Region is a line of the time line: what it is called there and the part of the world of its moments.
type Region struct{ Name, Of string }

// History is the pages of the moments, the people and the patents.
type History struct {
	Pages
	Subject leaves.Subject
	Pace    dates.Pace
	Marked  []int
	Regions []Region
	// Ways are the app's own pages that the line of time leads to.
	Ways   []told.Ref
	Credit string
	// Dates is how much room the dates have before the names of the moments; 0 for the usual.
	Dates int

	moments []*almanac.Moment // in the order of their years
	people  []*almanac.Person // in the order they lived
}

// Opened is the history with its moments and its people in order.
func (h History) Opened() *History {
	h.moments = h.Of.Moments.Where(func(*almanac.Moment) bool { return true })
	slices.SortStableFunc(h.moments, func(a, b *almanac.Moment) int { return cmp.Compare(a.Year, b.Year) })
	h.people = h.Of.People.Where(func(*almanac.Person) bool { return true })
	const unknown = 1 << 20 // after everyone whose years are known
	slices.SortStableFunc(h.people, func(a, b *almanac.Person) int {
		return cmp.Compare(cmp.Or(a.Year, unknown), cmp.Or(b.Year, unknown))
	})
	return &h
}

// Stands are where its pages are, by the sorts of what they are of.
func (h History) Stands() map[string]Home {
	return map[string]Home{
		almanac.MomentSort: {One: "the moment", Subject: h.Subject, View: MomentView, Back: h.way("History", "")},
		almanac.PersonSort: {One: "the person", Subject: h.Subject, View: PersonView, Back: h.way("People", PeopleView)},
		almanac.PatentSort: {One: "the patent", Subject: h.Subject, View: PatentView, Back: h.way("Patents", PatentsView)},
	}
}

func (h History) way(label, view string) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.To(leaves.At(h.Subject, view, ""))}
}

// Leaf is a page of the history; false where there is none.
func (h *History) Leaf(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return h.line(at)
	case MomentView:
		return h.moment(at.ID)
	case PlacesView:
		return h.choice("By place", ofPlace, h.places()), true
	case KindsView:
		return h.choice("By sort", ofKind, h.kinds()), true
	case PeopleView:
		return h.persons(at.From), true
	case PersonView:
		return h.person(at.ID)
	case PatentsView:
		return h.patents(at.From)
	case PatentView:
		return h.patent(at.ID)
	}
	return leaves.Leaf{}, false
}

func (h *History) places() (out []string) {
	for _, r := range h.Regions {
		out = append(out, r.Of)
	}
	return out
}

func (h *History) kinds() (out []string) {
	for _, m := range h.moments {
		if !slices.Contains(out, m.Kind) {
			out = append(out, m.Kind)
		}
	}
	slices.Sort(out)
	return out
}

// of are the moments a choice leaves.
func (h *History) of(with string) (out []*almanac.Moment) {
	for _, m := range h.moments {
		if with == "" || with == ofPlace+m.Region || with == ofKind+m.Kind {
			out = append(out, m)
		}
	}
	return out
}

func (h *History) choice(title, before string, of []string) leaves.Leaf {
	l := List{Title: title, Credit: h.Credit, Middle: h.way("History", ""), Foot: []leaves.Button{h.way("All moments", "")}}
	for _, name := range of {
		n := len(h.of(before + name))
		if n == 0 {
			continue
		}
		to := leaves.Link{Subject: h.Subject, Place: leaves.Place{With: before + name}}
		l.Rows = append(l.Rows, leaves.Item{Name: capital(name), End: strconv.Itoa(n), Act: leaves.To(to)})
	}
	return l.Leaf(0)
}

func capital(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

const (
	momentsWide, momentsTall = 8, 9
	lineWide, lineTall       = 572, 698 // how high the line of time is at the most
	lineLess                 = 150      // how much less it may be
	namesWide                = 412
	dateWide                 = 400
	momentLow                = 78
	nearShown, nearWithAShot = 4, 3
)

// line is the line of time over the moments that a page lists.
func (h *History) line(at leaves.Link) (leaves.Leaf, bool) {
	all := h.of(at.With)
	if len(all) == 0 {
		return leaves.Leaf{}, false
	}
	of := func(each, across, high int) []leaves.Block {
		part := leaves.PartOf(len(all), each, at.From)
		line := leaves.Timeline{Pace: h.Pace, Marked: h.Marked, Left: namesWide}
		for _, r := range h.Regions {
			band := leaves.Band{Name: r.Name}
			for i, m := range all {
				if m.Region != r.Of {
					continue
				}
				listed := i >= part.From && i < part.To
				act := h.Act(told.Ref(almanac.MomentSort + "/" + m.ID))
				if !listed {
					to := at
					to.From = i
					act = leaves.To(to)
				}
				band.Of = append(band.Of, leaves.Dated{Year: m.Year, Listed: listed, Act: act})
			}
			line.Bands = append(line.Bands, band)
		}
		rows := leaves.Items{First: cmp.Or(h.Dates, dateWide), Across: across, Low: momentLow}
		for _, m := range all[part.From:part.To] {
			rows.Rows = append(rows.Rows, h.row(m))
		}
		out := []leaves.Block{leaves.Draw{What: line.Draw, Low: high - lineLess, Most: high}}
		return append(flat(out, h.See("", h.ways(at)...)), rows)
	}
	out := leaves.Leaf{
		Title: "History", Kind: Sourced, Credit: h.Credit, Middle: h.way("People", PeopleView),
		Listing: leaves.Listing{Rows: len(all), Wide: momentsWide, Tall: momentsTall},
		Wide:    []leaves.Column{{Share: 1, Blocks: of(momentsWide, 2, lineWide)}}, Tall: of(momentsTall, 1, lineTall),
		Foot: []leaves.Button{h.way("By place", PlacesView), h.way("By sort", KindsView)},
	}
	if _, name, chosen := strings.Cut(at.With, ":"); chosen {
		out.Title = "History: " + name
		out.Foot = append(out.Foot, h.way("All moments", ""))
	}
	return out, true
}

// ways are the app's own pages but the one that is showing.
func (h *History) ways(at leaves.Link) (out []told.Ref) {
	at.From = 0
	for _, r := range h.Ways {
		if room, has := h.Link(r); has && room.Link != at {
			out = append(out, r)
		}
	}
	return out
}

// row is a moment in a list.
func (h *History) row(m *almanac.Moment) leaves.Item {
	return leaves.Item{Before: m.Date, BeforeUnder: m.Kind, Name: m.Name, Under: m.Place, Act: h.Act(told.Ref(almanac.MomentSort + "/" + m.ID))}
}

func (h *History) moment(id string) (leaves.Leaf, bool) {
	m := h.Of.Moments.One(id)
	if m == nil {
		return leaves.Leaf{}, false
	}
	ref := told.Ref(almanac.MomentSort + "/" + id)
	of := Page{Ref: ref, Thing: &m.Thing, Title: "Moment", Facts: [][2]string{{"When", m.Date}}}
	for _, f := range [][2]string{{"Where", m.Place}, {"Kind", m.Kind}, {"Contested", m.Contested}} {
		if f[1] != "" {
			of.Facts = append(of.Facts, f)
		}
	}
	for _, p := range m.People {
		of.See = append(of.See, told.Ref(almanac.PersonSort+"/"+p))
	}
	for _, o := range h.moments {
		of.Beside = append(of.Beside, told.Ref(almanac.MomentSort+"/"+o.ID))
	}
	same := h.of(ofKind + m.Kind)
	most := nearShown
	if len(m.Photographs) > 0 {
		most = nearWithAShot
	}
	if near := after(same, m, most); len(near) > 0 {
		rows := leaves.Items{First: cmp.Or(h.Dates, dateWide), Low: momentLow}
		for _, o := range near {
			rows.Rows = append(rows.Rows, h.row(o))
		}
		of.More = []leaves.Block{leaves.Bar{Title: "Of the same kind", Right: strconv.Itoa(len(same))}, rows}
	}
	return h.Pages.Leaf(of), true
}

// after are the n that follow one in a list, going round; never the one itself.
func after[T comparable](all []T, one T, n int) (out []T) {
	at := slices.Index(all, one)
	for i := 1; i < len(all) && len(out) < n; i++ {
		out = append(out, all[(at+i)%len(all)])
	}
	return out
}
