package leaves

// Place is where the reader is within a subject: a view of it, the thing the view is of and what was
// chosen on it. The zero one is the page the subject opens on. From is the first row that is showing of
// a list that takes more than a page. What is kept has the names of its fields.
type Place struct {
	View string `json:",omitempty"`
	ID   string `json:",omitempty"`
	With string `json:",omitempty"`
	From int    `json:",omitempty"`
}

// Link is a place in a subject, by the subject's number: 1 is that of the first tile, 0 the front page.
type Link struct {
	Subject Subject
	Place
}

// At is a place in a subject.
func At(subject Subject, view, id string) Link {
	return Link{Subject: subject, Place: Place{View: view, ID: id}}
}

// Kind is what a tap does once it has set what it sets.
type Kind int

const (
	None   Kind = iota
	Goes        // to Link
	Reads       // the article about the page
	Turns       // the dials of Dials by one step, up or down as By says
	Resets      // the dials of Dials to the first start
	Writes      // what the app itself does with Do, as to an entry of the reader's own
)

// Preset is a dial with what it is put at.
type Preset struct {
	Dial string
	To   int
}

// Act is what a tap on something does. The zero one does nothing: what has it does not answer.
type Act struct {
	Kind  Kind
	Link  Link
	Dials []string
	By    int
	Sets  []Preset
	Do    func() Link
}

// Does says that a tap on it does something.
func (a Act) Does() bool { return a.Kind != None || len(a.Sets) > 0 }

// To goes to a place, with some dials set on the way.
func To(at Link, sets ...Preset) Act { return Act{Kind: Goes, Link: at, Sets: sets} }

// Read has the article about the page fetched.
func Read() Act { return Act{Kind: Reads} }

// Turn turns dials by a step: -1 is down.
func Turn(by int, dials ...string) Act { return Act{Kind: Turns, By: by, Dials: dials} }

// Put sets dials where the reader is.
func Put(sets ...Preset) Act { return Act{Sets: sets} }

// Reset puts dials back.
func Reset(dials ...string) Act { return Act{Kind: Resets, Dials: dials} }

// Write has the app do something to what the reader has written, then goes to where do says.
func Write(do func() Link) Act { return Act{Kind: Writes, Do: do} }

// Button is a labelled way to do something; On is one that says what is chosen.
type Button struct {
	Label string
	Act   Act
	On    bool
}

// Part is the page of a list that is showing: From and To are its rows, Page and Pages which one it is
// of how many.
type Part struct{ From, To, Page, Pages int }

// PartOf is the page of a list of n rows, each to a page, that holds the row from.
func PartOf(n, each, from int) Part {
	pages := max(1, (n+each-1)/each)
	page := min(max(0, from/each), pages-1)
	return Part{From: page * each, To: min(n, (page+1)*each), Page: page, Pages: pages}
}
