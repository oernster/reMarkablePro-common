package article

import (
	"strings"
	"unicode"
)

// WithoutAside is s without the first bracketed aside of its first sentence
// , where Wikipedia puts pronunciations, dates and other names.
func WithoutAside(s string) string {
	open := strings.IndexByte(s, '(')
	if open < 0 || sentenceEnds(s[:open]) {
		return s
	}
	end := closing(s, open)
	if end < 0 {
		return s
	}
	return tidy(s[:open] + s[end+1:])
}

// sentenceEnds reports whether a full stop, a space and a capital come in s:
// the first sentence is then over.
func sentenceEnds(s string) bool {
	for {
		i := strings.Index(s, ". ")
		if i < 0 {
			return false
		}
		s = s[i+len(". "):]
		for _, r := range s {
			if unicode.IsUpper(r) {
				return true
			}
			break
		}
	}
}

// closing is where the bracket opened at open closes, inner brackets and all;
// -1 when it never does.
func closing(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return -1
}

// turned are the scripts written from right to left: a letter of one may be
// in the font, though drawn letter by letter from the left it reads as
// nonsense.
var turned = []*unicode.RangeTable{unicode.Arabic, unicode.Hebrew, unicode.Syriac, unicode.Thaana, unicode.Nko}

// lost stands for a run of letters that cannot be drawn until the brackets
// round it have been looked at. It is private to this file and never shown.
const lost = '\uE000'

// Drawable is s with every run of letters the font lacks left out, along
// with brackets left empty by it and labels left naming nothing:
// "(Arabic: ..., lit. 'star-taker')" becomes "(lit. 'star-taker')". has
// reports whether the font has a letter.
func Drawable(s string, has func(rune) bool) string {
	var b strings.Builder
	gone, dropped := false, false
	for _, r := range s {
		switch {
		case r == lost, !unicode.IsSpace(r) && (unicode.In(r, turned...) || !has(r)):
			if !gone {
				b.WriteRune(lost)
			}
			gone, dropped = true, true
			continue
		case gone && unicode.IsSpace(r):
			// A space inside a run of lost words goes with them; one is put
			// back by tidy where words follow.
			b.WriteRune(' ')
			continue
		}
		gone = false
		b.WriteRune(r)
	}
	if !dropped {
		return s
	}
	return tidy(strings.ReplaceAll(emptied(b.String()), string(lost), ""))
}

// emptied is s with each bracket holding a lost run mended: the pieces that
// lost their words go, the bracket with them when none is left.
func emptied(s string) string {
	var b strings.Builder
	for {
		open := strings.IndexByte(s, '(')
		end := -1
		if open >= 0 {
			end = closing(s, open)
		}
		if end < 0 {
			b.WriteString(s)
			return b.String()
		}
		b.WriteString(s[:open])
		if inner := s[open+1 : end]; !strings.ContainsRune(inner, lost) {
			b.WriteString(s[open : end+1])
		} else if kept := heldPieces(inner); kept != "" {
			b.WriteString("(" + kept + ")")
		}
		s = s[end+1:]
	}
}

// heldPieces are the pieces of a bracket, parted by commas and semicolons,
// that still say something once their lost runs are gone.
func heldPieces(inner string) string {
	var b strings.Builder
	for inner != "" {
		piece, mark := inner, ""
		if i := strings.IndexAny(inner, ",;"); i >= 0 {
			piece, mark = inner[:i], inner[i:i+1]
		}
		inner = inner[len(piece)+len(mark):]
		bare := strings.TrimSpace(strings.ReplaceAll(piece, string(lost), ""))
		if strings.ContainsRune(piece, lost) && (strings.HasSuffix(bare, ":") || !strings.ContainsFunc(bare, wordy)) {
			continue
		}
		b.WriteString(piece + mark)
	}
	return strings.Trim(b.String(), ",; ")
}

func wordy(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// tidy is s with single spaces and none before a mark that closes.
func tidy(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	for _, mark := range []string{",", ".", ";", ":", ")"} {
		s = strings.ReplaceAll(s, " "+mark, mark)
	}
	return s
}
