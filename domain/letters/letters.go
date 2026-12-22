// Package letters finds names by letters entered on a keyboard that has none
// with marks: how a name is folded to plain letters, which names letters find
// and in what order; what a key does to the letters entered so far. It
// imports the standard library only.
package letters

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// plain are the plain letters behind those with marks, lower case. An app
// holds with a test of its own that none of its names needs another.
var plain = behind(map[rune]string{
	'a': "àáâãäåāạ", 'c': "ç", 'd': "đ", 'e': "èéêëēễệ", 'i': "íîïīị", 'l': "ł",
	'n': "ñ", 'o': "òóôöøơ", 's': "ś", 'u': "ùúûüư", 'y': "ý",
})

func behind(marked map[rune]string) map[rune]rune {
	out := map[rune]rune{}
	for p, all := range marked {
		for _, r := range all {
			out[r] = p
		}
	}
	return out
}

// Fold is s as a search reads it: lower case, letters without their marks,
// its words parted by single spaces.
func Fold(s string) string {
	s = strings.Map(func(r rune) rune {
		r = unicode.ToLower(r)
		if p, ok := plain[r]; ok {
			return p
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return ' '
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// Find answers the places in folded, names already folded, of those with a
// word starting with typed, whatever the marks on typed's letters: first those
// whose name starts with it, then by name. Nothing typed finds none.
func Find(folded []string, typed string) []int {
	typed = Fold(typed)
	if typed == "" {
		return nil
	}
	var out []int
	for i, name := range folded {
		if strings.HasPrefix(name, typed) || strings.Contains(name, " "+typed) {
			out = append(out, i)
		}
	}
	later := func(i int) int {
		if strings.HasPrefix(folded[i], typed) {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(out, func(i, j int) int {
		return cmp.Or(cmp.Compare(later(i), later(j)), cmp.Compare(folded[i], folded[j]))
	})
	return out
}

// Entered is the text entered once a key has been tapped: without its last
// letter when the key deletes, else with what it types, a space for a key that
// types nothing. Text of most letters takes no more.
func Entered(text, types string, deletes bool, most int) string {
	written := []rune(text)
	switch {
	case deletes && len(written) > 0:
		return string(written[:len(written)-1])
	case deletes || len(written) >= most:
		return text
	case types == "":
		types = " "
	}
	return text + types
}
