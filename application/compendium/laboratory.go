package compendium

import (
	"strconv"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/kitchen"
	"remarkablepro-common/domain/told"
)

// The views of the experiments that every kitchen has. The two of the foods are of the view in their ID.
const (
	ScalerView = "scaler"
	TimesView  = "times"
	MixView    = "mix"
	WarmthView = "temperature"
	PartsView  = "parts"
	FoodsView  = "foods"
)

// StartAgain puts an experiment back to its first start.
const StartAgain = "Start again"

// The dials besides those of the parts.
const (
	wantDial       = "scaler.want"
	recipeDial     = "times.recipe"
	timesDial      = "times.over"
	celsiusDial    = "warmth.celsius"
	fahrenheitDial = "warmth.fahrenheit"
	scaleDial      = "warmth.scale"
)

// Shown is a part of a food with what it is called and its fill.
type Shown struct {
	Holds, Name string
	Fill        leaves.Fill
}

// Laboratory is the experiments of a kitchen: more or less of a recipe by weight and in its own measures,
// what a mix is made up of and a temperature on three scales.
type Laboratory struct {
	Pages
	Subject leaves.Subject
	// Offered are the foods to choose from; Foods is whose figures they are. With none there are no experiments by
	// weight.
	Offered []*almanac.Food
	Foods   string
	// Scale and Mixed are the parts of the scaler and of the mix at the first start, Want the batch wanted.
	Scale, Mixed []Start
	Want         int
	Parts        []Shown
	// Marks stand beside the thermometer, which goes from Cold to Hot by steps of Each and starts at Warm.
	Marks                 []Mark
	Cold, Hot, Each, Warm int
	MarksCredit           string
	// AtOnce is how many amounts of a recipe made more or less stand on a landscape and on a portrait page; more
	// of them go on to another. Zero has all on one.
	AtOnce [2]int
	// What stands under each experiment, by its view.
	Under map[string]Around
}

func (l *Laboratory) scale() parts { return parts{of: ScalerView, foods: l.Offered, start: l.Scale} }
func (l *Laboratory) mixed() parts { return parts{of: MixView, foods: l.Offered, start: l.Mixed} }

// of are the parts of an experiment by its view; false for one without any.
func (l *Laboratory) of(view string) (parts, bool) {
	if len(l.Offered) == 0 {
		return parts{}, false
	}
	switch view {
	case ScalerView:
		return l.scale(), true
	case MixView:
		return l.mixed(), true
	}
	return parts{}, false
}

func (l *Laboratory) at(view, of string, n int) leaves.Link {
	to := leaves.At(l.Subject, view, of)
	if view == FoodsView {
		to.With = strconv.Itoa(n)
	}
	return to
}

func (l *Laboratory) back(view string) leaves.Button {
	name := "Recipe scaler"
	if view == MixView {
		name = "Make-up of a mix"
	}
	return leaves.Button{Label: name, Act: leaves.To(leaves.At(l.Subject, view, ""))}
}

// Lab is the way back from an experiment.
func Lab(of leaves.Subject) leaves.Button {
	return leaves.Button{Label: "Laboratory", Act: leaves.To(leaves.At(of, "", ""))}
}

const (
	leastCelsius, mostCelsius       = -27_315, 30_000 // in hundredths of a degree
	leastFahrenheit, mostFahrenheit = -45_967, 57_200
	hundredths                      = 100
)

// Rack adds the dials of the experiments to a rack.
func (l *Laboratory) Rack(r dials.Rack) {
	if len(l.Offered) > 0 {
		l.scale().rack(r)
		l.mixed().rack(r)
	}
	r[wantDial] = dials.Dial{Least: leastWant, First: l.Want, Most: mostGrams, Per: 1, Taps: ByWeight}
	n := len(l.Scales())
	r[recipeDial] = dials.Dial{Most: n - 1, Per: 1, Taps: [][2]int{{n, 1}}}
	r[timesDial] = dials.Dial{First: 1, Most: len(kitchen.Batches) - 1, Per: 1, Taps: [][2]int{{len(kitchen.Batches), 1}}}
	degree := [][2]int{{12_000, hundredths}, {mostFahrenheit, 5 * hundredths}}
	r[celsiusDial] = dials.Dial{Least: leastCelsius, First: l.Warm * hundredths, Most: mostCelsius, Per: hundredths, Taps: degree}
	first := int(kitchen.Fahrenheit(float64(l.Warm)) * hundredths)
	r[fahrenheitDial] = dials.Dial{Least: leastFahrenheit, First: first, Most: mostFahrenheit, Per: hundredths, Taps: degree}
	r[scaleDial] = dials.Dial{Most: 1, Per: 1, Taps: [][2]int{{1, 1}}}
}

// Settled puts the dials right that depend on the one turned.
func (l *Laboratory) Settled(r dials.Rack, s dials.Set, turned string) dials.Set {
	switch turned {
	case celsiusDial:
		return r.With(s, fahrenheitDial, r[fahrenheitDial].Of(kitchen.Fahrenheit(r.In(s, celsiusDial))))
	case fahrenheitDial:
		return r.With(s, celsiusDial, r[celsiusDial].Of(kitchen.Celsius(r.In(s, fahrenheitDial))))
	}
	if len(l.Offered) == 0 {
		return s
	}
	return l.mixed().settled(r, l.scale().settled(r, s))
}

// Times is the way to a recipe made more or less; false for one that cannot be.
func (l *Laboratory) Times(id string) (leaves.Button, bool) {
	for i, r := range l.Scales() {
		if r.ID == id {
			return leaves.Button{Label: "Make more or less", Act: leaves.To(leaves.At(l.Subject, TimesView, ""), leaves.Preset{Dial: recipeDial, To: i})}, true
		}
	}
	return leaves.Button{}, false
}

// Leaf is a page of these experiments; false where there is none.
func (l *Laboratory) Leaf(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	if len(l.Offered) == 0 && (at.View == ScalerView || at.View == MixView) {
		return leaves.Leaf{}, false
	}
	switch at.View {
	case ScalerView:
		return l.scaler(d), true
	case TimesView:
		return l.times(d, at.From), true
	case MixView:
		return l.mix(d), true
	case WarmthView:
		return l.warmth(d), true
	case PartsView:
		if of, has := l.of(at.ID); has {
			return of.which(d, l, at.ID), true
		}
	case FoodsView:
		n, err := strconv.Atoi(at.With)
		if of, has := l.of(at.ID); has && err == nil && n >= 0 && n < MostParts {
			return of.list(d, l, at.ID, n, at.From), true
		}
	}
	return leaves.Leaf{}, false
}

// under is what stands under an experiment.
func (l *Laboratory) under(view string) []leaves.Block {
	of := l.Under[view]
	var out []leaves.Block
	if len(of.Says) > 0 {
		out = append(out, leaves.Say{Words: of.Says, Whole: true})
	}
	return append(out, l.See("See also", of.See...)...)
}

// OnTheTablet begins the credit of what is worked out.
const OnTheTablet = "Worked out on the tablet."

const drawnShare = 1.2

func (l *Laboratory) scaler(d leaves.Reckoner) leaves.Leaf {
	of := l.scale().in(d)
	before := masses(of)
	want := d.In(wantDial)
	after := kitchen.Scaled(before, want)
	set := append(l.scale().settings(d), d.Setting(wantDial, "You want", Grams))
	bars := make([]Amount, len(of))
	for i, p := range of {
		bars[i] = Amount{Name: p.Food.Name, Before: before[i], After: after[i], Fill: fills[i]}
	}
	all := kitchen.Sum(before)
	left := []leaves.Block{
		leaves.Settings{Rows: pairs(set)}, leaves.Big{Label: leaves.Num(want/all) + " times over", Value: Grams(want)},
		leaves.Say{Words: []string{"The parts make " + leaves.Num(all) + " g as they stand."}, Whole: true},
	}
	right := []leaves.Block{leaves.Bar{Title: "Before (white) and after"}, leaves.Draw{What: Amounts(bars), Low: amountLow * len(bars), Most: amountMost * len(bars)}}
	under := l.under(ScalerView)
	foot := append(l.scale().foot(d, l, ScalerView), leaves.Button{Label: "In cups", Act: leaves.To(leaves.At(l.Subject, TimesView, ""))})
	return leaves.Leaf{
		Title: "Recipe scaler", Kind: WorkedOut, Credit: OnTheTablet + " New amount = amount × wanted batch ÷ old batch.", Middle: Lab(l.Subject), Foot: foot,
		Wide: []leaves.Column{{Share: 1, Blocks: flat(left, under)}, {Share: drawnShare, Blocks: right}}, Tall: flat(left, right, under),
	}
}

func (l *Laboratory) times(d leaves.Reckoner, from int) leaves.Leaf {
	all := l.Scales()
	r := all[d.At(recipeDial)]
	by := kitchen.Batches[d.At(timesDial)]
	which := d.Setting(recipeDial, "Recipe", func(float64) string { return r.Name })
	which.Limits = counted(len(all), "recipes")
	times := d.Setting(timesDial, "Times over", func(v float64) string { return kitchen.Batches[int(v)].String() })
	over := make([]string, len(kitchen.Batches))
	for i, b := range kitchen.Batches {
		over[i] = b.String()
	}
	times.Limits = leaves.Joined(over)
	table := leaves.Table{Heads: []string{"As printed", by.String() + " times over"}, Shares: []float64{1, 1}, Low: timesLow}
	for _, a := range r.Amounts {
		now, made := kitchen.Made(a, by)
		if !made {
			now = "as printed"
		}
		table.Rows = append(table.Rows, []string{a, now})
	}
	set := []leaves.Block{leaves.Settings{Rows: [][]leaves.Setting{{which}, {times}}}, leaves.Facts{Rows: bookOf(r)}}
	listing := leaves.Listing{}
	if n := len(table.Rows); l.AtOnce != [2]int{} && n > min(l.AtOnce[0], l.AtOnce[1]) {
		listing = leaves.Listing{Rows: n, Wide: l.AtOnce[0], Tall: l.AtOnce[1]}
	}
	amounts := func(each int) []leaves.Block {
		part := table
		if listing.Rows > 0 {
			p := leaves.PartOf(listing.Rows, each, from)
			part.Rows = table.Rows[p.From:p.To]
		}
		if len(r.Amounts) > recipesInTwo { // they need the room of the bar
			return []leaves.Block{part}
		}
		return []leaves.Block{leaves.Bar{Title: "Its amounts"}, part}
	}
	under := l.under(TimesView)
	foot := []leaves.Button{{Label: "The recipe", Act: l.Act(told.Ref(almanac.RecipeSort + "/" + r.ID))}}
	if len(l.Offered) > 0 {
		foot = append(foot, leaves.Button{Label: "By weight", Act: leaves.To(leaves.At(l.Subject, ScalerView, ""))})
	}
	return leaves.Leaf{
		Title: "Recipe scaler", Called: r.Name + ", more or less", Kind: WorkedOut, Credit: joined(some("Recipe: "+r.From.Name+", "+r.From.Licence+".", OnTheTablet), " "), Middle: Lab(l.Subject),
		Foot:    append(foot, leaves.Button{Label: StartAgain, Act: leaves.Reset(recipeDial, timesDial)}),
		Listing: listing,
		Wide:    []leaves.Column{{Share: 1, Blocks: flat(set, under)}, {Share: drawnShare, Blocks: amounts(listing.Wide)}}, Tall: flat(set, amounts(listing.Tall), under),
	}
}

const (
	amountLow, amountMost = 130, 300
	timesLow              = 60
	madeLow, madeMost     = 200, 340
)

func (l *Laboratory) mix(d leaves.Reckoner) leaves.Leaf {
	of := l.mixed().in(d)
	names := make([]string, len(l.Parts))
	for i, p := range l.Parts {
		names[i] = p.Holds
	}
	made := kitchen.Mix(of, names)
	var stack []Share
	key := leaves.Key{Across: 2}
	for i, p := range l.Parts {
		stack = append(stack, Share{Of: made.Of[i], Fill: p.Fill})
		key.Rows = append(key.Rows, leaves.Keyed{Fill: p.Fill, Words: p.Name, End: leaves.Num(made.Of[i]) + "%"})
	}
	const rest = "the rest"
	stack = append(stack, Share{Of: made.Rest, Fill: restFill, Name: rest}, Share{Of: made.Unknown, Fill: unknownFill})
	key.Rows = append(key.Rows, leaves.Keyed{Fill: restFill, Words: rest, End: leaves.Num(made.Rest) + "%"}, leaves.Keyed{Fill: unknownFill, Words: "not known", End: leaves.Num(made.Unknown) + "%"})
	set := []leaves.Block{leaves.Settings{Rows: pairs(l.mixed().settings(d))}}
	first := l.Parts[0]
	drawn := []leaves.Block{
		leaves.Bar{Title: "In 100 g of the mix", Right: "grams"}, leaves.Draw{What: Stacked(stack), Low: madeLow, Most: madeMost}, key,
		leaves.Big{Label: capital(first.Name) + " in all " + Grams(made.All), Value: leaves.Num(made.Of[0]*made.All/hundredths) + " g"},
	}
	under := l.under(MixView)
	return leaves.Leaf{
		Title: "Make-up of a mix", Kind: WorkedOut, Credit: OnTheTablet + " Foods: " + l.Foods, Middle: Lab(l.Subject), Foot: l.mixed().foot(d, l, MixView),
		Wide: []leaves.Column{{Share: 1, Blocks: flat(set, under)}, {Share: drawnShare, Blocks: drawn}}, Tall: flat(set, drawn, under),
	}
}

func (l *Laboratory) warmth(d leaves.Reckoner) leaves.Leaf {
	c, f := d.In(celsiusDial), d.In(fahrenheitDial)
	set, other, to, label := d.Setting(celsiusDial, "Temperature", leaves.With("°C")), leaves.Big{Label: "Fahrenheit", Value: leaves.With("°F")(f)}, 1, "Set Fahrenheit"
	if d.At(scaleDial) == 1 {
		set, other, to, label = d.Setting(fahrenheitDial, "Temperature", leaves.With("°F")), leaves.Big{Label: "Celsius", Value: leaves.With("°C")(c)}, 0, "Set Celsius"
	}
	left := []leaves.Block{leaves.Settings{Rows: [][]leaves.Setting{{set}}}, other, leaves.Big{Label: "Kelvin", Value: leaves.With("K")(kitchen.Kelvin(c)), Fill: leaves.White}}
	drawn := []leaves.Block{leaves.Bar{Title: "Where it stands"}, leaves.Draw{What: Ladder(l.Marks, l.Cold, l.Hot, l.Each, c), Low: ladderLow, Weight: 2}}
	under := l.under(WarmthView)
	return leaves.Leaf{
		Title: "Temperature", Kind: WorkedOut, Credit: joined(some(OnTheTablet+" °F = °C × 9 ÷ 5 + 32; K = °C + 273.15.", l.MarksCredit), " "), Middle: Lab(l.Subject),
		Foot: []leaves.Button{{Label: label, Act: leaves.Put(leaves.Preset{Dial: scaleDial, To: to})}, {Label: StartAgain, Act: leaves.Reset(celsiusDial, fahrenheitDial, scaleDial)}},
		Wide: []leaves.Column{{Share: 1, Blocks: flat(left, under)}, {Share: 1, Blocks: drawn}}, Tall: flat(left, drawn, under),
	}
}

const ladderLow = 640
