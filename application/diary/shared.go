package diary

import "remarkablepro-common/application/leaves"

// Shared is a page that every app's diary has the same: what went wrong, whatever is entered, a copy, what
// goes in and what it cost. It answers false for the pages that are the app's own.
func (d *Diary) Shared(at leaves.Link) (leaves.Leaf, bool) {
	if d.trouble != nil && (d.trouble.lost || d.trouble.at == at) {
		return d.troubled(d.trouble), true
	}
	switch at.View {
	case CopyView:
		return d.copying(), true
	case ComingView:
		return d.coming()
	case HeldView:
		return d.heldOnes(at.From), true
	}
	e, has := d.One(at.ID)
	if !has {
		return leaves.Leaf{}, false
	}
	switch at.View {
	case TypeView:
		return d.typing(e, at)
	case FigureView:
		return d.figure(e, at)
	case ChoiceView:
		return d.choice(e, at)
	case DayView:
		return d.day(e, at)
	case LineView:
		return d.line(e, at)
	case LinesView:
		return d.allLines(e, at.From), true
	case CostView:
		return d.cost(e, at.From)
	case ScaleView:
		return d.scale(e, at)
	case RemoveView:
		return d.removal(e), d.IsKept(e)
	}
	return leaves.Leaf{}, false
}
