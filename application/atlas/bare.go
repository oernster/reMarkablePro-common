package atlas

// Bare answers what the topic of most pages need not: a page about nothing alone, with no
// article and nothing beside it. A topic has it within and answers for itself where there is
// more.
type Bare struct{}

// Reading is no article.
func (Bare) Reading() string { return "" }

// Matter is nothing.
func (Bare) Matter() (Thing, bool) { return Thing{}, false }

// Step has nowhere to go.
func (Bare) Step(int) {}
