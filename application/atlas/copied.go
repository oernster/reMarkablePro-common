package atlas

// Copied says where the copy of what the reader recorded is and what it is. Short is what is
// missing from it, if anything.
type Copied struct {
	Title, Where, Path, Short string
	Says                      []string
}

// CopySays are the words of every such page: what the copy of an app holds, how it gets off the
// tablet and that what is recorded stays.
func CopySays(app, holds, stays string) []string {
	return []string{
		"It opens in any web browser, with " + holds + ".",
		"Fetch it over the cable or your own network, the way " + app + " was put on this tablet. " + app + " sends it nowhere.",
		"Copying again writes the file afresh. " + stays,
	}
}
