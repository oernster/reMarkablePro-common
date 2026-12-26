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
	spare *image.RGBA // a frame done with, for the next white one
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
	f.faces[key] = remember(fc)
	return f.faces[key]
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
	v     view
}

// New starts a transparent frame of width by height.
func New(f *Fonts, width, height int) Canvas {
	return Canvas{Img: image.NewRGBA(image.Rect(0, 0, width, height)), fonts: f}
}

// Again hands back a frame nothing will look at any more: the next white one of its size
// is drawn on it. A frame is 14 MB, so a run that draws thousands spends most of its time
// making them otherwise.
func (f *Fonts) Again(frame *image.RGBA) { f.spare = frame }

// NewWhite starts a white frame of width by height, the ground of a screen.
func NewWhite(f *Fonts, width, height int) Canvas {
	c := Canvas{Img: f.spare, fonts: f}
	if f.spare == nil || f.spare.Rect != image.Rect(0, 0, width, height) {
		c = New(f, width, height)
	}
	f.spare = nil
	c.Fill(c.Img.Bounds(), theme.White)
	return c
}

// Fill paints a rectangle in one colour.
func (c Canvas) Fill(r image.Rectangle, col color.Color) {
	draw.Draw(c.Img, c.v.rect(r), image.NewUniform(col), image.Point{}, draw.Src)
}

// Pen draws into a rasterizer that covers only a shape's bounding box; it
// places frame coordinates on the image through the canvas's view, then
// moves them into the box.
type Pen struct {
	z      *vector.Rasterizer
	ox, oy float64
	v      view
}

func (p Pen) px(x float64) float32 { return float32(p.v.x(x) - p.ox) }
func (p Pen) py(y float64) float32 { return float32(p.v.y(y) - p.oy) }

func (p Pen) MoveTo(x, y float64) { p.z.MoveTo(p.px(x), p.py(y)) }
func (p Pen) LineTo(x, y float64) { p.z.LineTo(p.px(x), p.py(y)) }
func (p Pen) CubeTo(ax, ay, bx, by, x, y float64) {
	p.z.CubeTo(p.px(ax), p.py(ay), p.px(bx), p.py(by), p.px(x), p.py(y))
}

// Close closes the current path.
func (p Pen) Close() { p.z.ClosePath() }

// Shape rasterises the path built by build inside box and paints it in col.
// A rasterizer the size of the whole frame per shape cost 27 s for a test
// run of four frames; one the size of the shape is what the work needs.
func (c Canvas) Shape(col color.Color, box image.Rectangle, build func(p Pen)) {
	box = c.v.rect(box).Inset(-1).Intersect(c.Img.Bounds())
	if box.Empty() {
		return
	}
	z := vector.NewRasterizer(box.Dx(), box.Dy())
	build(Pen{z: z, ox: float64(box.Min.X), oy: float64(box.Min.Y), v: c.v})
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
	if rad == 0 && c.v.k() == 1 {
		c.square(r, int(width), fill, edge)
		return
	}
	if fill != nil {
		c.Polygon(RoundRectPoints(r, rad), fill)
	}
	inner := r.Inset(int(width))
	c.Shape(edge, r, func(p Pen) {
		PolygonPath(p, RoundRectPoints(r, rad))
		PolygonPath(p, reversed(RoundRectPoints(inner, math.Max(rad-width, 0))))
	})
}

// square is Panel with square corners on whole pixels, where there is no
// curve to trace: filling took a fifth of the time on the tablet.
func (c Canvas) square(r image.Rectangle, width int, fill, edge color.Color) {
	paint := func(r image.Rectangle, col color.Color) {
		draw.Draw(c.Img, c.v.rect(r), image.NewUniform(col), image.Point{}, draw.Over)
	}
	if fill != nil {
		paint(r, fill)
	}
	in := r.Inset(width)
	if in.Empty() {
		paint(r, edge)
		return
	}
	paint(image.Rect(r.Min.X, r.Min.Y, r.Max.X, in.Min.Y), edge)
	paint(image.Rect(r.Min.X, in.Max.Y, r.Max.X, r.Max.Y), edge)
	paint(image.Rect(r.Min.X, in.Min.Y, in.Min.X, in.Max.Y), edge)
	paint(image.Rect(in.Max.X, in.Min.Y, r.Max.X, in.Max.Y), edge)
}

// Picture draws img scaled into r; the caller gives r img's shape. Bilinear
// scaling smooths a picture drawn larger than it came; one of r's own size is
// copied as it is.
func (c Canvas) Picture(img image.Image, r image.Rectangle) {
	if at := c.v.rect(r); at.Size() == img.Bounds().Size() {
		draw.Draw(c.Img, at, img, img.Bounds().Min, draw.Over)
		return
	}
	xdraw.BiLinear.Scale(c.Img, c.v.rect(r), img, img.Bounds(), draw.Over, nil)
}
