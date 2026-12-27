// Package webcopy writes what a reader recorded as one web page that needs nothing but itself, their
// handwriting drawn on it. What is recorded stands in it a second time as data, which Read reads back.
package webcopy

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"image/color"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/infrastructure/atomic"
	"remarkablepro-common/infrastructure/strokes"
)

//go:embed page.html
var page string

// Copies writes an app's copies, each in place of the one before.
type Copies struct {
	path   string
	pages  *template.Template
	format int
	inks   func(ink.Hue) color.RGBA
}

// To writes them at path. The things a copy holds are drawn by the app's own template, in which
// "drawing" draws a Drawing; format versions the data and inks are the colours a pen writes in.
func To(path, things string, format int, inks func(ink.Hue) color.RGBA) Copies {
	pages := template.Must(template.New("copy").Parse(page))
	template.Must(pages.New("things").Parse(things))
	return Copies{path, pages, format, inks}
}

// Page is what a copy holds: Says stands under its title, Things are what the app's template
// draws and State is the data within it.
type Page struct {
	Title, Says   string
	Things, State any
}

// content is the data within a copy.
type content struct {
	Format int
	State  any
}

// Write writes a copy and answers where it is.
func (c Copies) Write(of Page) (path string, err error) {
	var out bytes.Buffer
	err = c.pages.Execute(&out, struct {
		Page
		Data content
	}{of, content{c.format, of.State}})
	if err == nil {
		err = atomic.Write(c.path, out.Bytes())
	}
	return c.path, err
}

// Drawing is handwriting on a web page: what it is of and the part of its own page that is shown.
type Drawing struct {
	Of               string
	Page             bool // it is a whole page
	X, Y, Wide, High int
	Lines            []Line
}

// Line is a stroke of a Drawing with its colour as a web page has it.
type Line struct {
	strokes.Line
	Colour string
}

// Drawn is handwriting shown as far as it reaches.
func (c Copies) Drawn(what string, of []ink.Stroke) Drawing {
	return c.within(ink.Covered(of), Drawing{Of: what}, of)
}

// Pages are the pages of a notebook that show any ink, each whole.
func (c Copies) Pages(what string, of ink.Book) (all []Drawing) {
	for _, p := range of.Pages {
		var seen []ink.Stroke
		p.Seen(func(s ink.Stroke) { seen = append(seen, s) })
		if len(seen) > 0 {
			all = append(all, c.within(ink.Whole, Drawing{Of: what, Page: true}, seen))
		}
	}
	return all
}

func (c Copies) within(box ink.Box, d Drawing, of []ink.Stroke) Drawing {
	d.X, d.Y, d.Wide, d.High = int(box.X0), int(box.Y0), int(box.X1-box.X0)+1, int(box.Y1-box.Y0)+1
	for _, l := range strokes.Lines(of) {
		col := c.inks(l.Hue)
		d.Lines = append(d.Lines, Line{l, fmt.Sprintf("#%02x%02x%02x", col.R, col.G, col.B)})
	}
	return d
}

// ErrDamaged is a page with no data in it that can be read.
var ErrDamaged = errors.New("the copy is damaged")

// The marks that stand round the data.
var before, after = []byte(`<script type="application/json" id="data">`), []byte(`</script>`)

// Read reads the data of a copy's web page back.
func Read[S any](page []byte, format int) (state S, err error) {
	_, rest, has := bytes.Cut(page, before)
	data, _, ends := bytes.Cut(rest, after)
	if !has || !ends {
		return state, ErrDamaged
	}
	var c struct {
		Format int
		State  json.RawMessage
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return state, fmt.Errorf("%w: %w", ErrDamaged, err)
	}
	if c.Format != format {
		return state, fmt.Errorf("%w: format %d", ErrDamaged, c.Format)
	}
	return state, json.Unmarshal(c.State, &state)
}
