package testkit

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"regexp"
	"strings"
	"testing"
)

// asks are the ways a web page asks for something that is not in it.
var asks = regexp.MustCompile(`(?i)https?:|//[a-z]|\b(src|href|srcset|action)\s*=|@import|url\(`)

// StandsAlone fails a test over a web page that asks for anything but itself. It answers how many of
// each element the page has, with its words.
func StandsAlone(t *testing.T, page []byte) (elements map[string]int, words string) {
	t.Helper()
	if found := asks.FindAll(page, -1); len(found) != 0 {
		t.Errorf("it asks for %q", found)
	}
	d := xml.NewDecoder(bytes.NewReader(page))
	d.Strict, d.AutoClose, d.Entity = false, xml.HTMLAutoClose, xml.HTMLEntity
	elements = map[string]int{}
	var said strings.Builder
	for {
		token, err := d.Token()
		if errors.Is(err, io.EOF) {
			return elements, said.String()
		}
		if err != nil {
			t.Fatal(err)
		}
		switch is := token.(type) {
		case xml.StartElement:
			elements[is.Name.Local]++
		case xml.CharData:
			said.Write(is)
		}
	}
}
