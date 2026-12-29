package diary

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/letters"
	"remarkablepro-common/domain/record"
)

// The pages something is entered on. The entry is the ID of their place and the slot its With.
const (
	TypeView   = "type"
	FigureView = "figure"
	ChoiceView = "choice"
	DayView    = "day"
)

// The letters and the figures one slot takes.
const (
	mostLetters = 60
	mostFigures = 8
)

// draft is what the keys entered on a page; a page that has none yet starts from what is there.
type draft struct {
	at   leaves.Link
	text string
}

// blank is one thing of an entry that the keys enter: what it is called, what stands there and what putting
// something else makes of the entry; false for what cannot be put there.
type blank struct {
	label, limits, now string
	put                func(string) (record.Entry, bool)
}

// blank is a slot of an entry, a field or a part of an ingredient; false for none.
func (d *Diary) blank(e record.Entry, slot string) (blank, bool) {
	if no, part, is := cutLine(slot); is {
		return d.ofLine(e, no, part), true
	}
	f, has := d.SortOf(e.Sort).Field(slot)
	out := blank{label: f.Name, now: e.Facts[f.ID], put: func(s string) (record.Entry, bool) { return e.With(f.ID, s), true }}
	switch f.Kind {
	case record.Written:
		w := e.Words[f.ID]
		out.now, out.put = w.Typed, func(s string) (record.Entry, bool) { return e.Writing(f.ID, w.Typing(s)), true }
	case record.Figure:
		out.label, out.limits = labelled(f), limits(f)
		out.put = func(s string) (record.Entry, bool) {
			v, takes := f.Takes(s)
			return e.With(f.ID, v), takes || s == ""
		}
	}
	return out, has
}

// labelled is the name of a figure with its unit.
func labelled(f record.Field) string {
	if unit := strings.TrimSpace(f.Unit); unit != "" {
		return f.Name + ", " + unit
	}
	return f.Name
}

func limits(f record.Field) string {
	return "From " + leaves.Exact(f.Least) + " to " + leaves.Exact(f.Most) + "."
}

func short(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// entered is what was typed on a page so far.
func (d *Diary) entered(at leaves.Link, now string) string {
	if d.draft.at == at {
		return d.draft.text
	}
	return now
}

// press is a key of a page that enters text of its own: types is what it enters, nothing where it
// deletes.
func (d *Diary) press(at leaves.Link, now, types string, most int) leaves.Act {
	return leaves.Write(func() leaves.Link {
		text := d.entered(at, now)
		if text == "" {
			types = strings.ToUpper(types)
		}
		d.draft = draft{at: at, text: letters.Entered(text, types, types == "", most)}
		return at
	})
}

// back is where an entry's slot stands, with what was being typed let go.
func (d *Diary) back(e record.Entry, slot string) leaves.Button {
	return leaves.Button{Label: "Leave it as it was", Act: leaves.Write(func() leaves.Link {
		d.draft = draft{}
		return d.place(e, slot)
	})}
}

// sets puts what was entered on a page in its slot.
func (d *Diary) sets(e record.Entry, at leaves.Link) leaves.Button {
	return leaves.Button{Label: "Set it", Act: leaves.Write(func() leaves.Link {
		b, _ := d.blank(e, at.With)
		now, _ := b.put(d.entered(at, b.now))
		d.draft = draft{}
		return d.Change(now, d.place(now, at.With))
	})}
}

// typing is the page of the keys.
func (d *Diary) typing(e record.Entry, at leaves.Link) (leaves.Leaf, bool) {
	b, has := d.blank(e, at.With)
	if !has {
		return leaves.Leaf{}, false
	}
	out := d.Leaf(d.SortOf(e.Sort).Title, "", leaves.Button{}, d.back(e, at.With), d.sets(e, at))
	blocks := []leaves.Block{Label(b.label), leaves.Typed{Words: d.entered(at, b.now), On: true}}
	if f, _ := d.SortOf(e.Sort).Field(at.With); f.Kind == record.Written {
		blocks = append(blocks, Said("What you type takes the place of what you wrote by hand."))
	}
	return Both(out, append(blocks, leaves.Keys{
		Types:   func(s string) leaves.Act { return d.press(at, b.now, s, mostLetters) },
		Deletes: d.press(at, b.now, "", mostLetters),
	})...), true
}

// Label is the name of what is entered under it.
func Label(words string) leaves.Say {
	const plus = 4
	return leaves.Say{Words: []string{words}, Whole: true, Looks: leaves.Bold, Plus: plus}
}

// figure is the page of the figures. What is no number or past the limits cannot be set.
func (d *Diary) figure(e record.Entry, at leaves.Link) (leaves.Leaf, bool) {
	b, has := d.blank(e, at.With)
	if !has {
		return leaves.Leaf{}, false
	}
	text := d.entered(at, b.now)
	foot := []leaves.Button{d.back(e, at.With)}
	if _, takes := b.put(text); takes {
		foot = append(foot, d.sets(e, at))
	}
	out := d.Leaf(d.SortOf(e.Sort).Title, "", leaves.Button{}, foot...)
	says := []leaves.Block{Label(b.label), leaves.Typed{Words: text, On: true}, Said(b.limits, "Leave it empty if you do not know.")}
	return TwoAcross(out, 1, says, []leaves.Block{leaves.Pad{
		Types:   func(s string) leaves.Act { return d.press(at, b.now, s, mostFigures) },
		Deletes: d.press(at, b.now, "", mostFigures),
	}}), true
}

// Choosing is the page of a choice: Title stands over it and Bar over the names where there are any. Wide
// and Tall are how many are across; EachWide and EachTall how many stand on a page, 0 for all. Under stands
// beneath them. Other offers to write one that is not there. Cut shortens a long name on its button; it is kept whole.
type Choosing struct {
	Title, Bar, Credit string
	Names              []string
	Wide, Tall         int
	EachWide, EachTall int
	Low, Most          int
	Under              []leaves.Block
	Other, Cut         bool
}

func (d *Diary) choice(e record.Entry, at leaves.Link) (leaves.Leaf, bool) {
	f, has := d.SortOf(e.Sort).Field(at.With)
	c, of := d.Choosing[at.With]
	if !has || !of {
		return leaves.Leaf{}, false
	}
	names := c.Names
	if len(names) == 0 {
		names = f.Names
	}
	now := e.Facts[f.ID]
	puts := func(name string, to leaves.Link) leaves.Act {
		return leaves.Write(func() leaves.Link { return d.Change(e.With(f.ID, name), to) })
	}
	back := d.place(e, f.ID)
	foot := []leaves.Button{{Label: "Leave it empty", Act: puts("", back)}}
	if c.Other {
		foot = append([]leaves.Button{way("Write another", d.Link(TypeView, e.No, f.ID))}, foot...)
	}
	onward := back // a list of more than a page is left once something is chosen
	if c.EachWide == 0 {
		onward, foot = at, append(foot, way("Done", back))
	}
	page := func(across, each int) []leaves.Block {
		part := leaves.PartOf(len(names), cmp.Or(each, len(names)), at.From)
		var out []leaves.Block
		if c.Bar != "" {
			out = append(out, leaves.Bar{Title: c.Bar, Right: strconv.Itoa(part.From+1) + " to " + strconv.Itoa(part.To) + " of " + strconv.Itoa(len(names))})
		}
		of := leaves.Choices{Across: across, Low: c.Low, Most: c.Most, Cut: c.Cut}
		for _, n := range names[part.From:part.To] {
			of.Of = append(of.Of, leaves.Button{Label: n, On: n == now, Act: puts(n, onward)})
		}
		if now != "" && !slices.Contains(names, now) {
			out = append(out, Said("You wrote: "+now+"."))
		}
		return append(append(out, of), c.Under...)
	}
	out := d.Leaf(c.Title, c.Credit, leaves.Button{}, foot...)
	out.Listing = leaves.Listing{Rows: len(names), Wide: c.EachWide, Tall: c.EachTall}
	out.Wide, out.Tall = []leaves.Column{{Share: 1, Blocks: page(c.Wide, c.EachWide)}}, page(c.Tall, c.EachTall)
	return out, true
}

// monthsOfYear is how many months a year on is.
const monthsOfYear = 12

// day is the page the day of an entry is put right on. None is later than today.
func (d *Diary) day(e record.Entry, at leaves.Link) (leaves.Leaf, bool) {
	f, has := d.SortOf(e.Sort).Field(at.With)
	if !has {
		return leaves.Leaf{}, false
	}
	to := func(day dates.Date) leaves.Act {
		if day.After(d.Today()) {
			return leaves.Act{}
		}
		return leaves.Write(func() leaves.Link {
			e.Day = day
			return d.Change(e, at)
		})
	}
	dial := func(label, layout string, on func(by int) dates.Date) []leaves.Setting {
		return []leaves.Setting{{Label: label, Value: e.Day.Format(layout), Less: to(on(-1)), More: to(on(1))}}
	}
	out := d.Leaf(f.Name, "", leaves.Button{}, leaves.Button{Label: "Today", Act: to(d.Today()), On: e.Day == d.Today()}, way("Done", d.place(e, f.ID)))
	return Both(out, Label(record.Said(e)), leaves.Settings{Rows: [][]leaves.Setting{
		dial("Day", "Monday 2", e.Day.AddDays),
		dial("Month", "January", e.Day.AddMonths),
		dial("Year", "2006", func(by int) dates.Date { return e.Day.AddMonths(by * monthsOfYear) }),
	}}, Said("No day is later than today by the tablet's clock.")), true
}
