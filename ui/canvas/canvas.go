// Package canvas draws shapes and text into a frame: the drawing every app on
// the tablet shares, with its fonts built into the binary.
package canvas

import (
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"

	"remarkablepro-common/ui/theme"
)

// DejaVu Sans and DejaVu Serif 2.37; licence in fonts/LICENSE-DejaVu.txt.
var (
	//go:embed fonts/DejaVuSans.ttf
	regularTTF []byte
	//go:embed fonts/DejaVuSans-Bold.ttf
	boldTTF []byte
	//go:embed fonts/DejaVuSerif-Bold.ttf
	serifBoldTTF []byte
	//go:embed fonts/DejaVuSerif-Italic.ttf
	serifItalicTTF []byte
)

// Style is a typeface and weight: the sans the dashboard is set in and the
// serif a newspaper's masthead and headlines are.
type Style int

// The styles, in the order of the embedded fonts.
const (
	Sans Style = iota
	SansBold
	SerifBold
	SerifItalic
)

// styleOf is the sans style for the older bold-or-not choice.
func styleOf(isBold bool) Style {
	if isBold {
		return SansBold
	}
	return Sans
}

const (
	// kappa places cubic control points so four curves approximate a circle.
	kappa = 0.5522847498
	// cornerSteps is how many straight pieces approximate a rounded corner.
	cornerSteps = 8
	// fontDPI makes a face's Size equal to its height in pixels.
	fontDPI = 72
)

type faceKey struct {
	size  int
	style Style
}

// Fonts holds the parsed embedded fonts and the faces made from them.
type Fonts struct {
	fonts []*opentype.Font
	faces map[faceKey]font.Face
}

// NewFonts parses the embedded fonts. A failure is a build defect, since the
// font files are part of the binary.
func NewFonts() (*Fonts, error) {
	f := &Fonts{faces: map[faceKey]font.Face{}}
	for _, ttf := range [][]byte{regularTTF, boldTTF, serifBoldTTF, serifItalicTTF} {
		parsed, err := opentype.Parse(ttf)
		if err != nil {
			return nil, fmt.Errorf("embedded font %d: %w", len(f.fonts), err)
		}
		f.fonts = append(f.fonts, parsed)
	}
	return f, nil
}

func (f *Fonts) face(size int, style Style) font.Face {
	key := faceKey{size, style}
	if fc, ok := f.faces[key]; ok {
		return fc
	}
	src := f.fonts[style]
	// NewFace fails only for a non-positive size or DPI; both are constants
	// of this package, so a failure here is a programming defect.
	fc, err := opentype.NewFace(src, &opentype.FaceOptions{Size: float64(size), DPI: fontDPI, Hinting: font.HintingFull})
	if err != nil {
		panic(err)
	}
	f.faces[key] = fc
	return fc
}

// Anchor positions text horizontally against its x coordinate.
type Anchor int

const (
	Start Anchor = iota
	Middle
	End
)

// Canvas is one frame being drawn.
type Canvas struct {
	Img   *image.RGBA
	fonts *Fonts
}

// New starts a transparent frame of width by height.
func New(f *Fonts, width, height int) Canvas {
	return Canvas{Img: image.NewRGBA(image.Rect(0, 0, width, height)), fonts: f}
}

// NewWhite starts a white frame of width by height, the ground of a screen.
func NewWhite(f *Fonts, width, height int) Canvas {
	c := New(f, width, height)
	c.Fill(c.Img.Bounds(), theme.White)
	return c
}

// Fill paints a rectangle in one colour.
func (c Canvas) Fill(r image.Rectangle, col color.Color) {
	draw.Draw(c.Img, r, image.NewUniform(col), image.Point{}, draw.Src)
}

// Pen draws into a rasterizer that covers only a shape's bounding box; it
// moves frame coordinates into the box.
type Pen struct {
	z      *vector.Rasterizer
	ox, oy float64
}

func (p Pen) MoveTo(x, y float64) { p.z.MoveTo(float32(x-p.ox), float32(y-p.oy)) }
func (p Pen) LineTo(x, y float64) { p.z.LineTo(float32(x-p.ox), float32(y-p.oy)) }
func (p Pen) CubeTo(ax, ay, bx, by, x, y float64) {
	p.z.CubeTo(float32(ax-p.ox), float32(ay-p.oy), float32(bx-p.ox), float32(by-p.oy), float32(x-p.ox), float32(y-p.oy))
}

// Close closes the current path.
func (p Pen) Close() { p.z.ClosePath() }

// Shape rasterises the path built by build inside box and paints it in col.
// A rasterizer the size of the whole frame per shape cost 27 s for a test
// run of four frames; one the size of the shape is what the work needs.
func (c Canvas) Shape(col color.Color, box image.Rectangle, build func(p Pen)) {
	box = box.Inset(-1).Intersect(c.Img.Bounds())
	if box.Empty() {
		return
	}
	z := vector.NewRasterizer(box.Dx(), box.Dy())
	build(Pen{z: z, ox: float64(box.Min.X), oy: float64(box.Min.Y)})
	z.Draw(c.Img, box, image.NewUniform(col), image.Point{})
}

// Bounds is the whole-pixel box around points.
func Bounds(pts [][2]float64) image.Rectangle {
	minX, minY, maxX, maxY := pts[0][0], pts[0][1], pts[0][0], pts[0][1]
	for _, p := range pts {
		minX, minY = math.Min(minX, p[0]), math.Min(minY, p[1])
		maxX, maxY = math.Max(maxX, p[0]), math.Max(maxY, p[1])
	}
	return image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY)))
}

// CircleBox is the box around a circle.
func CircleBox(cx, cy, r float64) image.Rectangle {
	return Bounds([][2]float64{{cx - r, cy - r}, {cx + r, cy + r}})
}

// CirclePath adds a circle; the direction decides whether it adds or cuts.
func CirclePath(p Pen, cx, cy, r float64, clockwise bool) {
	k, s := kappa*r, 1.0
	if !clockwise {
		s = -1
	}
	p.MoveTo(cx+r, cy)
	p.CubeTo(cx+r, cy+s*k, cx+k, cy+s*r, cx, cy+s*r)
	p.CubeTo(cx-k, cy+s*r, cx-r, cy+s*k, cx-r, cy)
	p.CubeTo(cx-r, cy-s*k, cx-k, cy-s*r, cx, cy-s*r)
	p.CubeTo(cx+k, cy-s*r, cx+r, cy-s*k, cx+r, cy)
	p.Close()
}

// PolygonPath adds a closed polygon.
func PolygonPath(p Pen, pts [][2]float64) {
	p.MoveTo(pts[0][0], pts[0][1])
	for _, pt := range pts[1:] {
		p.LineTo(pt[0], pt[1])
	}
	p.Close()
}

// Disc paints a filled circle.
func (c Canvas) Disc(cx, cy, r float64, col color.Color) {
	c.Shape(col, CircleBox(cx, cy, r), func(p Pen) { CirclePath(p, cx, cy, r, true) })
}

// Ring paints a circle's outline of the given width, inside its radius.
func (c Canvas) Ring(cx, cy, r, width float64, col color.Color) {
	c.Shape(col, CircleBox(cx, cy, r), func(p Pen) {
		CirclePath(p, cx, cy, r, true)
		CirclePath(p, cx, cy, r-width, false)
	})
}

// Polygon paints a filled polygon.
func (c Canvas) Polygon(pts [][2]float64, col color.Color) {
	c.Shape(col, Bounds(pts), func(p Pen) { PolygonPath(p, pts) })
}

// Line draws a segment of the given width with round ends.
func (c Canvas) Line(x1, y1, x2, y2, width float64, col color.Color) {
	dx, dy := x2-x1, y2-y1
	if length := math.Hypot(dx, dy); length > 0 {
		nx, ny := -dy/length*width/2, dx/length*width/2
		c.Polygon([][2]float64{{x1 + nx, y1 + ny}, {x2 + nx, y2 + ny}, {x2 - nx, y2 - ny}, {x1 - nx, y1 - ny}}, col)
	}
	c.Disc(x1, y1, width/2, col)
	c.Disc(x2, y2, width/2, col)
}

// Polyline joins points with round-jointed segments, each in its own colour.
func (c Canvas) Polyline(pts [][2]float64, width float64, colour func(i int) color.Color) {
	for i := 1; i < len(pts); i++ {
		c.Line(pts[i-1][0], pts[i-1][1], pts[i][0], pts[i][1], width, colour(i))
	}
}

// RoundRectPoints walks a rounded rectangle clockwise.
func RoundRectPoints(r image.Rectangle, rad float64) [][2]float64 {
	x0, y0, x1, y1 := float64(r.Min.X), float64(r.Min.Y), float64(r.Max.X), float64(r.Max.Y)
	centres := [][2]float64{{x1 - rad, y0 + rad}, {x1 - rad, y1 - rad}, {x0 + rad, y1 - rad}, {x0 + rad, y0 + rad}}
	var pts [][2]float64
	for corner, ctr := range centres {
		start := -math.Pi/2 + float64(corner)*math.Pi/2
		for i := 0; i <= cornerSteps; i++ {
			a := start + float64(i)/cornerSteps*math.Pi/2
			pts = append(pts, [2]float64{ctr[0] + rad*math.Cos(a), ctr[1] + rad*math.Sin(a)})
		}
	}
	return pts
}

func reversed(pts [][2]float64) [][2]float64 {
	out := make([][2]float64, len(pts))
	for i, pt := range pts {
		out[len(pts)-1-i] = pt
	}
	return out
}

// Panel draws a rounded outline of the given width, filled when fill is set.
func (c Canvas) Panel(r image.Rectangle, rad, width float64, fill, edge color.Color) {
	if fill != nil {
		c.Polygon(RoundRectPoints(r, rad), fill)
	}
	inner := r.Inset(int(width))
	c.Shape(edge, r, func(p Pen) {
		PolygonPath(p, RoundRectPoints(r, rad))
		PolygonPath(p, reversed(RoundRectPoints(inner, math.Max(rad-width, 0))))
	})
}

// TextWidth measures a string at a size in pixels, in sans.
func (c Canvas) TextWidth(s string, size int, isBold bool) int {
	return c.StyledWidth(s, size, styleOf(isBold))
}

// TextHeight is how far a line of sans at a size reaches above and below
// its baseline, from the font's own metrics: what a box must hold for any
// word to sit inside it.
func (c Canvas) TextHeight(size int, isBold bool) (ascent, descent int) {
	m := c.fonts.face(size, styleOf(isBold)).Metrics()
	return m.Ascent.Ceil(), m.Descent.Ceil()
}

// StyledWidth measures a string at a size in pixels, in a style.
func (c Canvas) StyledWidth(s string, size int, st Style) int {
	return font.MeasureString(c.fonts.face(size, st), s).Ceil()
}

// Fits reports whether s fits a width at a size, in sans.
func (c Canvas) Fits(width, size int, isBold bool) func(string) bool {
	return c.StyledFits(width, size, styleOf(isBold))
}

// StyledFits reports whether s fits a width at a size, in a style.
func (c Canvas) StyledFits(width, size int, st Style) func(string) bool {
	return func(s string) bool { return c.StyledWidth(s, size, st) <= width }
}

// Text draws s in sans with its baseline at y, anchored at x; it returns the
// x where the text ends.
func (c Canvas) Text(s string, x, y, size int, isBold bool, col color.Color, a Anchor) int {
	return c.StyledText(s, x, y, size, styleOf(isBold), col, a)
}

// StyledText draws s in a style with its baseline at y, anchored at x; it
// returns the x where the text ends.
func (c Canvas) StyledText(s string, x, y, size int, st Style, col color.Color, a Anchor) int {
	f := c.fonts.face(size, st)
	w := font.MeasureString(f, s).Ceil()
	switch a {
	case Middle:
		x -= w / 2
	case End:
		x -= w
	}
	d := font.Drawer{Dst: c.Img, Src: image.NewUniform(col), Face: f, Dot: fixed.P(x, y)}
	d.DrawString(s)
	return x + w
}

// Picture draws img scaled into r; the caller gives r img's shape. Bilinear
// scaling smooths a picture drawn larger than it came.
func (c Canvas) Picture(img image.Image, r image.Rectangle) {
	xdraw.BiLinear.Scale(c.Img, r, img, img.Bounds(), draw.Over, nil)
}
