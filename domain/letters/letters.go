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

// Fold is s as a search reads it: lower case, letters without their marks, each
// that is two letters run together as those two, its words parted by single
// spaces.
func Fold(s string) string {
	var out strings.Builder
	for _, r := range s {
		r = unicode.ToLower(r)
		if p, ok := plain[r]; ok {
			out.WriteString(p)
			continue
		}
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			r = ' '
		}
		out.WriteRune(r)
	}
	return strings.Join(strings.Fields(out.String()), " ")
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
