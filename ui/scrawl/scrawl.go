// Package scrawl writes sample words by hand in a notebook, for the pictures an
// app is shown by.
package scrawl

import (
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/hand"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
)

// size is how many units of the page one of a letter's takes.
const size = 4.6

// Says writes words from (x, y) on the page with the tools in hand. It panics at a
// letter the hand does not have, so that no picture is short of one.
func Says(n *notebook.Notebook, words string, x, y float64) {
	lines, _ := Lines(words)
	for _, l := range lines {
		Pass(n, l, func(p [2]float64) ink.Point { return ink.Point{X: x + p[0]*size, Y: y + p[1]*size} })
	}
}

// Lines are those of hand.Lines, which a picture is drawn from too.
func Lines(words string) (lines [][][2]float64, wide float64) { return hand.Lines(words) }

// Pass draws a stroke, pressed less as it starts and ends.
func Pass(n *notebook.Notebook, through [][2]float64, at func([2]float64) ink.Point) {
	const least, more = 0.35, 0.5
	n.Down(at(through[0]), surface.Nib{Pressure: least})
	for i, p := range through {
		way := float64(i) / float64(len(through))
		n.Moved(at(p), surface.Nib{Pressure: least + more*4*way*(1-way)})
	}
	n.Up()
}
