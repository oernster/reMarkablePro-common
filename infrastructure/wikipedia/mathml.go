package wikipedia

import (
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
)

// NoEquation stands for an equation that cannot be written on one line
// .
const NoEquation = "[equation]"

// Raised and Lowered are the figures and signs that have small forms in the
// font.
var (
	Raised = map[rune]rune{
		'0': '⁰', '1': '¹', '2': '²', '3': '³', '4': '⁴', '5': '⁵', '6': '⁶', '7': '⁷', '8': '⁸', '9': '⁹',
		'+': '⁺', '-': '⁻', '−': '⁻', '=': '⁼', '(': '⁽', ')': '⁾', 'n': 'ⁿ', 'i': 'ⁱ',
	}
	Lowered = map[rune]rune{
		'0': '₀', '1': '₁', '2': '₂', '3': '₃', '4': '₄', '5': '₅', '6': '₆', '7': '₇', '8': '₈', '9': '₉',
		'+': '₊', '-': '₋', '−': '₋', '=': '₌', '(': '₍', ')': '₎',
	}
)

// small is s in small letters; when one has no small form, s behind mark, in
// brackets when it is more than one letter.
func small(s string, forms map[rune]rune, mark string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range strings.ReplaceAll(s, " ", "") {
		f, ok := forms[r]
		if !ok {
			if utf8.RuneCountInString(s) == 1 {
				return mark + s
			}
			return mark + "(" + s + ")"
		}
		b.WriteRune(f)
	}
	return b.String()
}

func raise(s string) string { return small(s, Raised, "^") }
func lower(s string) string { return small(s, Lowered, "_") }

// Signs written with a space on each side; a plus or a minus only between two
// terms.
const (
	relations = "=≈≠≡≃≅∼∝<>≤≥≪≫→⇒⇔↔×⋅·∈±"
	additions = "+-−"
)

// equation is a MathML element as one line of text; ok is false when it holds
// a part that has no such form.
func equation(n *html.Node) (line string, ok bool) {
	m := mathWriter{ok: true}
	line = strings.Join(strings.Fields(m.write(n)), " ")
	return line, m.ok && line != ""
}

type mathWriter struct{ ok bool }

// arguments are an element's child elements, written.
func (m *mathWriter) arguments(n *html.Node, want int) []string {
	var out []string
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			out = append(out, m.write(c))
		}
	}
	if len(out) != want {
		m.ok = false
		return make([]string, want)
	}
	return out
}

func (m *mathWriter) write(n *html.Node) string {
	switch n.Data {
	case "math", "semantics", "mrow", "mstyle", "mpadded":
		return m.row(n)
	case "mi", "mn", "mtext":
		s := strings.TrimSpace(textOf(n))
		if n.Data != "mn" && utf8.RuneCountInString(s) > 1 {
			return " " + s + " " // a word, such as sin
		}
		return s
	case "mo":
		return operator(textOf(n))
	case "mspace":
		return " "
	case "annotation", "annotation-xml":
		return ""
	case "mfrac":
		a := m.arguments(n, 2)
		return grouped(a[0]) + "/" + grouped(a[1])
	case "msqrt":
		return "√" + grouped(m.row(n))
	case "msup":
		a := m.arguments(n, 2)
		return powerBase(a[0]) + raise(a[1])
	case "msub":
		a := m.arguments(n, 2)
		return strings.TrimSpace(a[0]) + lower(a[1])
	case "msubsup":
		a := m.arguments(n, 3)
		return strings.TrimSpace(a[0]) + lower(a[1]) + raise(a[2])
	}
	m.ok = false
	return ""
}

// row is an element's children side by side, a plus or minus with no term
// before it kept against the term after.
func (m *mathWriter) row(n *html.Node) string {
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			continue
		}
		s := m.write(c)
		if bare := strings.TrimSpace(s); bare != "" && strings.Contains(additions, bare) {
			before := strings.TrimSpace(b.String())
			if last, _ := utf8.DecodeLastRuneInString(before); before == "" || strings.ContainsRune(relations+"([{", last) {
				s = bare
			}
		}
		b.WriteString(s)
	}
	return b.String()
}

// operator is a sign as written between its terms. Signs that show nothing,
// such as the invisible times, are dropped.
func operator(s string) string {
	s = strings.TrimFunc(s, func(r rune) bool { return r >= '\u2061' && r <= '\u2064' || r == ' ' || r == '\n' || r == '\t' })
	switch {
	case s == "":
		return ""
	case strings.Contains(relations+additions, s), utf8.RuneCountInString(s) > 1:
		return " " + s + " "
	case s == ",":
		return ", "
	}
	return s
}

// grouped is a term in brackets when it is more than one.
func grouped(s string) string {
	s = strings.TrimSpace(s)
	if strings.ContainsAny(s, " /") {
		return "(" + s + ")"
	}
	return s
}

// powerBase is what a power is raised on: a fraction or a sum in brackets.
func powerBase(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		return s
	}
	return grouped(s)
}

// textOf is every letter under n.
func textOf(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(textOf(c))
	}
	return b.String()
}
