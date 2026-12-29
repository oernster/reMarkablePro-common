package leafkit

import (
	"reflect"
	"strings"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
)

// letterWide is how wide a letter is of its size, near enough for a drawing with no fonts to measure by.
const letterWide = 0.6

// Room is one of a size for a drawing.
func Room(w, h float64) leaves.Room {
	return leaves.Room{W: w, H: h, Width: func(words string, px int, _ leaves.Looks) float64 { return letterWide * float64(len(words)*px) }}
}

// rooms are those that every drawing is drawn in: a wide one and a tall one.
var rooms = []leaves.Room{Room(1400, 700), Room(900, 1100)}

// Page is what stands on a page: every word of it, those of its drawings as well. Also every act.
type Page struct {
	Words []string
	Acts  []leaves.Act
	Ways  map[string]leaves.Act // the acts of the buttons, by their labels
}

// Of reads a page or any part of one.
func Of(of any) Page {
	p := Page{Ways: map[string]leaves.Act{}}
	p.read(reflect.ValueOf(of))
	return p
}

// Says is every word in one line.
func (p Page) Says() string { return strings.Join(p.Words, " | ") }

func (p *Page) read(v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		if v.Len() > 0 {
			p.Words = append(p.Words, v.String())
		}
	case reflect.Interface, reflect.Pointer:
		if !v.IsNil() {
			p.read(v.Elem())
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			p.read(v.Index(i))
		}
	case reflect.Func:
		if draw, is := v.Interface().(leaves.Drawing); is && draw != nil {
			for _, r := range rooms {
				p.read(reflect.ValueOf(draw(r)))
			}
		}
	case reflect.Struct:
		p.whole(v)
	}
}

// whole reads a struct: an act is kept as it is, all else by its fields.
func (p *Page) whole(v reflect.Value) {
	switch of := v.Interface().(type) {
	case leaves.Act:
		p.Acts = append(p.Acts, of)
		return
	case leaves.Lands, ink.Stroke:
		return // the whole world's outlines; what no letters are in
	case leaves.Button:
		p.Ways[of.Label] = of.Act
	}
	for i := range v.NumField() {
		p.read(v.Field(i))
	}
}
