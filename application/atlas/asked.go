package atlas

import (
	"cmp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// What a search says where Wikipedia may be asked instead.
const (
	AskTitle = "Find"
	AskLabel = "Look on Wikipedia"
	AskWords = "Wikipedia may have an article on it. Asking needs Wi-Fi."
	askMore  = " Fewer letters find more; accents do not matter."
)

// Asking is s for an app that offers Wikipedia: under AskTitle where the app has no title of its own, with what was typed to be looked
// for there where nothing here is called so. Says answers how the asking goes for a title, empty where it
// has not begun.
func (s Search) Asking(says func(title string) string) Search {
	s.Title = cmp.Or(s.Title, AskTitle)
	if s.None == "" {
		return s
	}
	first, size := utf8.DecodeRuneInString(strings.TrimSpace(s.Typed))
	s.Ask = string(unicode.ToUpper(first)) + strings.TrimSpace(s.Typed)[size:]
	s.None += askMore
	s.Says = says(s.Ask)
	return s
}
