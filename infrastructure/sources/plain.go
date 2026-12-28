package sources

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/text/unicode/norm"
)

// ErrNoWords is a document whose words cannot be read here, as those of a PDF.
var ErrNoWords = errors.New("its words cannot be read")

// pdf begins a file of that kind.
const pdf = "%PDF"

// pointed is a paper's mark of one reference by its number; raised is what a paper raises
// that holds such marks alone.
var (
	pointed = regexp.MustCompile(`<xref[^>]*ref-type="bibr"[^>]*>\s*(?:<[a-z][^>]*>\s*)*\d{1,3}\s*(?:</[a-z]+>\s*)*</xref>`)
	raised  = regexp.MustCompile(`<sup>[\s,\x{2013}-]*(?:` + gone + `[\s,\x{2013}-]*)+</sup>`)
)

// folio is the number of a printed page, which a book on the web has in the middle of its sentences.
var folio = regexp.MustCompile(`<span[^>]*class=["']page(?:no|num)["'][^>]*>(?:[^<]|</?a\b[^>]*>)*</span>`)

// noted is a letter in brackets that leads to a transcriber's note, close behind a word. One before a word,
// as in "[T]he", is a letter of the quotation and stays.
var noted = regexp.MustCompile(`([\pL\pP])\[[A-Z]\](\s|$)`)

// gone stands for a mark until what raises it is taken out as well.
const gone = "<gone/>"

// Plain is the words of an XML or HTML document with no space between them, since where a
// line or a cell ends says nothing of its words. The numbers of references and of
// a book's pages are left out.
func Plain(body []byte) (string, error) {
	if bytes.HasPrefix(body, []byte(pdf)) {
		return "", ErrNoWords
	}
	body = folio.ReplaceAll(body, nil)
	body = raised.ReplaceAll(pointed.ReplaceAll(body, []byte(gone)), nil)
	words, err := marked(body)
	if err != nil {
		words, err = loose(body)
	}
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrNoWords, err)
	}
	if words = tight(noted.ReplaceAllString(words, "$1$2")); words == "" {
		return "", ErrNoWords
	}
	return words, nil
}

// marked is the words of a document whose every mark is closed.
func marked(body []byte) (string, error) {
	d := xml.NewDecoder(bytes.NewReader(body))
	d.Strict, d.AutoClose, d.Entity = false, xml.HTMLAutoClose, xml.HTMLEntity
	var out strings.Builder
	for {
		t, err := d.Token()
		if errors.Is(err, io.EOF) {
			return out.String(), nil
		}
		if err != nil {
			return "", err
		}
		if words, ok := t.(xml.CharData); ok {
			out.Write(words)
		}
	}
}

// escaped is a letter by its number in four digits, as a script writes one that is not plain.
const (
	escape      = `\u`
	hexadecimal = 16
)

var escaped = regexp.MustCompile(`\\u[0-9a-fA-F]{4}`)

// loose is the words of a page as a browser takes them, whatever is wrong with its marks: those
// a script holds among them, since some pages keep theirs there.
func loose(body []byte) (string, error) {
	z := html.NewTokenizer(bytes.NewReader(body))
	var out strings.Builder
	for {
		switch z.Next() {
		case html.ErrorToken:
			if err := z.Err(); !errors.Is(err, io.EOF) {
				return "", err
			}
			return escaped.ReplaceAllStringFunc(out.String(), func(e string) string {
				n, _ := strconv.ParseUint(e[len(escape):], hexadecimal, 32) // the pattern makes sure of it
				return string(rune(n))
			}), nil
		case html.TextToken:
			out.WriteString(html.UnescapeString(string(z.Raw())))
		}
	}
}

// reference is the mark of some in a paper: their numbers in brackets or what is left of one
// without its numbers.
var reference = regexp.MustCompile(`\[[\d,\x{2013}-]*\]|\([,\x{2013}-]*\)`)

// minus is the sign of a number below 0.
const minus = '\u2212'

// slanted is the sign that a text without type puts round what was in italics.
const slanted = '_'

// tight is words with no space, no sign of italics nor a sign that is never seen; a raised or lowered digit is a
// plain one, as a file writes it that says so by its markup.
func tight(words string) string {
	return reference.ReplaceAllString(strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.Is(unicode.Cf, r) || r == slanted {
			return -1
		}
		if r == minus { // which many a page writes as a hyphen
			return '-'
		}
		return r
	}, norm.NFKC.String(words)), "")
}

// column is the head of a cell's column, which stands last in a phrase made of a table's row.
var column = regexp.MustCompile(` \[(.+)\]$`)

// between parts the head of such a row from its cell.
const between = ": "

// Stands says that phrase stands in a document of these plain words, whole or as a row of a
// table whose parts all do.
func Stands(plain, phrase string) bool {
	if strings.Contains(plain, tight(phrase)) {
		return true
	}
	parts := strings.Split(column.ReplaceAllString(phrase, between+"$1"), between)
	return len(parts) > 1 && !slices.ContainsFunc(parts, func(p string) bool { return !strings.Contains(plain, tight(p)) })
}
