package writing

import (
	"context"
	"fmt"
	"image"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/screens"
)

// picks takes up a tool or changes one, drawing only the tools.
func (b *open) picks(s Spot) bool {
	n, t := b.n, b.n.Tools()
	switch s.Act {
	case Tool:
		b.tool(s.At)
	case PickPen:
		n.Take(t.WithPen(ink.Pen(s.At)))
	case PickThickness:
		n.Take(t.WithThickness(ink.Thickness(s.At)))
	case PickHue:
		n.Take(t.WithHue(ink.Hue(s.At)))
	case PickRubber:
		t.Tool, t.Rubber = notebook.Rubs, notebook.Rubber(s.At)
		n.Take(t)
	case RubRound:
		t.Tool = notebook.RubsRound
		n.Take(t)
	case Forget:
		b.look.Open = Shut
		n.Forget()
	default:
		return false
	}
	b.retooled()
	return true
}

// retooled draws the tools again with the choices that opened or shut and lets
// go of what was selected: a whole page took too long to answer a tap.
func (b *open) retooled() {
	if b.frame == nil {
		return
	}
	shut, g := b.panel, b.geometry()
	b.part(image.Rect(0, 0, b.frame.Rect.Max.X, g.Bar[0].Max.Y))
	b.part(shut.Union(b.panel))
	b.redraw(ink.Box{})
}

// inks does what changes only the ink.
func (b *open) inks(act Act) bool {
	n := b.n
	var box ink.Box
	switch act {
	case Undo:
		box = n.Undo()
	case Redo:
		box = n.Redo()
	case CopyInk:
		n.Copy()
	case CutInk:
		box = n.Cut()
	case DropInk:
		box = n.Delete()
	case PasteInk:
		box = n.Paste(b.geometry().Shown(b.look.Lower))
	default:
		return false
	}
	b.redraw(box)
	return true
}

// tools are what the pen does with each tool along the top, with its choices.
var tools = map[int]struct {
	does notebook.Tool
	open Panel
}{
	BarPen:         {notebook.Writes, Pens},
	BarHighlighter: {notebook.Highlights, Highlighters},
	BarEraser:      {notebook.Rubs, Erasers},
	BarSelect:      {notebook.Selects, Selecting},
	BarLayers:      {open: Layers},
	BarPaper:       {open: Papers},
}

// tool takes a tool in hand; the one already in it opens its choices, else
// shuts them.
func (b *open) tool(i int) {
	t, now := tools[i], b.n.Tools()
	opens := t.open == Layers || t.open == Papers
	switch again := InHand(now, b.look) == i; {
	case again && b.look.Open != Shut:
		b.look.Open = Shut
	case again || opens:
		b.look.Open = t.open
	default:
		b.look.Open, now.Tool = Shut, t.does
	}
	b.n.Take(now) // which lets go of what is selected
}

// does is what changes the whole page showing or leaves it.
func (b *open) does(ctx context.Context, s Spot) (gone bool) {
	n := b.n
	switch s.Act {
	case Menu:
		b.aside(func() { gone = b.Menu(ctx, b.shown.Over(b.draw)) })
		return gone
	case Finish:
		b.leave()
	case Turn:
		n.Turn(s.At)
		b.save()
	case AddPage:
		n.AddPage()
		b.save()
	case RemovePage:
		return b.sure(ctx, n.Page().Blank(), notebook.RemovePageAsk, notebook.RemovePageYes, n.RemovePage)
	case Half:
		b.look.Lower = !b.look.Lower
	case EmptyPage:
		b.look.Open = Shut
		n.Empty()
	case OnLayer:
		n.OnLayer(s.At)
	case HideLayer:
		n.HideLayer(s.At)
	case DoLayer:
		what := notebook.LayerDoes(s.At)
		blank := what != notebook.LayerDrop || len(n.Page().Layer().Strokes) == 0
		return b.sure(ctx, blank, notebook.DropLayerAsk, notebook.DropLayerYes, func() { n.Layer(what) })
	case PickPaper:
		n.Rule(ink.Paper(s.At))
	}
	return false
}

// sure does something at once when it is safe, else once asked.
func (b *open) sure(ctx context.Context, safe bool, asks, yes string, does func()) (gone bool) {
	c := 0
	if !safe {
		b.aside(func() { c = b.Session.Choose(ctx, asks, []string{yes}, screens.NoControl) })
	}
	if c == 0 {
		does()
	}
	return c == screens.Gone
}

// leave is done with the notebook. When the ink cannot be saved it stays once
// to say so.
func (b *open) leave() {
	if b.flush(); b.n.Unsaved() && !b.warned {
		b.warned = true
		return
	}
	b.left = true
}

// save saves the notebook beside the writing.
func (b *open) save() {
	b.unsaved = nil
	if b.saving != nil || !b.n.Unsaved() {
		return
	}
	work, done := b.n.Saving(), make(chan error, 1)
	b.saving = done
	go func() { done <- tried(work) }()
}

// tried is what work answers, a panic told as a failure.
func tried(work func() error) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()
	return work()
}

// saved takes how a save went. One that failed is tried again at the next
// change.
func (b *open) saved(err error) {
	b.saving = nil
	b.n.Saved(err)
	b.redraw(ink.Box{})
	if err == nil {
		b.warned = false
		b.changed()
	}
}

// await waits for the save under way.
func (b *open) await() {
	if b.saving != nil {
		b.n.Saved(<-b.saving)
		b.saving = nil
	}
}

// own has the app answer a tap on a place of its own, once nothing is being saved, so that
// it may take the notebook away.
func (b *open) own(s Spot) {
	b.await()
	switch b.Own(s, b.n) {
	case Taken:
		b.left, b.taken = true, true
	case Whole:
		b.draw()
	default:
		b.part(b.geometry().Strip)
		b.redraw(ink.Box{}) // which shows a note it told
	}
}

// flush saves what is not saved yet and waits for it.
func (b *open) flush() {
	if b.taken {
		return
	}
	b.n.Up()
	b.unsaved, b.still = nil, nil
	b.await()
	if b.n.Unsaved() {
		b.n.Saved(tried(b.n.Saving()))
	}
}
