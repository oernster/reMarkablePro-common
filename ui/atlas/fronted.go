package atlas

// FrontTile is a subject's tile on a front page that also tells of the thing of the day, with a line
// under its name.
type FrontTile struct {
	Tile
	UnderY int
}

// FrontDay is where such a front page starts and how tall the thing of the day is on a wide one.
const FrontDay, FrontTall = 152, 1290

// SixBeside are the tiles of six subjects beside the thing of the day, under it on a tall page.
func (g Geometry) SixBeside() (out []FrontTile) {
	const (
		apart              = 24
		aside, over, words = 20, 18, 134 // what is round a drawing; words is under it
		nameUp, underUp    = 68, 22
		across, down       = 2, 3 // how many tiles stand along each side
		wideX              = 704
		tallTop, tallTall  = 736, 1244
	)
	area := rect(wideX, FrontDay, g.Width-Margin-wideX, FrontTall)
	if !g.Wide() {
		area = rect(Side, tallTop, SideRoom, tallTall)
	}
	for _, t := range Tiles(Grid(area, across, down, apart), aside, words, nameUp) {
		t.Art.Min.Y = t.Box.Min.Y + over
		out = append(out, FrontTile{Tile: t, UnderY: t.Box.Max.Y - underUp})
	}
	return out
}
