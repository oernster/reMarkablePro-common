package geography

import "math"

// Extent is the part of the world an atlas has a map of, in degrees.
type Extent struct {
	West, South, East, North float64
	// Squeeze is how long a degree of longitude is drawn beside one of latitude
	// while the whole map shows. Closer in it is what it is on the ground.
	Squeeze float64
	// MostZoom is how many times the whole map's scale can be doubled.
	MostZoom int
}

// leastSqueeze stops a view of the far north from being drawn ever taller.
const leastSqueeze = 0.2

// View is the part of an extent on the map: its middle and how many times
// the whole map's scale has been doubled. Apps keep views in their files, so its
// names stay as they are.
type View struct {
	Middle Place
	Zoom   int
}

// Whole is the view of all of e.
func (e Extent) Whole() View {
	const half = 2
	return View{Middle: Place{(e.West + e.East) / half, (e.South + e.North) / half}}
}

// Has reports whether p is within e.
func (e Extent) Has(p Place) bool {
	return p.Lon >= e.West && p.Lon <= e.East && p.Lat >= e.South && p.Lat <= e.North
}

// Usable is v held within what a view of e can be, for one read from a file.
func (e Extent) Usable(v View) View {
	if math.IsNaN(v.Middle.Lon) || math.IsNaN(v.Middle.Lat) {
		return e.Whole()
	}
	v.Middle.Lon = max(e.West, min(v.Middle.Lon, e.East))
	v.Middle.Lat = max(e.South, min(v.Middle.Lat, e.North))
	v.Zoom = max(0, min(v.Zoom, e.MostZoom))
	return v
}

// Zoomed is v at by doublings more about the place about; false when that is
// past a limit.
func (e Extent) Zoomed(v View, by int, about Place) (View, bool) {
	z := v.Zoom + by
	if z < 0 || z > e.MostZoom {
		return v, false
	}
	return View{Middle: about, Zoom: z}, true
}

// Frame is a view on a map of a size in pixels: it turns places into pixels
// from the map's top left corner and back.
type Frame struct {
	View
	Width, Height int
	// perLon and perLat are pixels to a degree.
	perLon, perLat float64
}

// On is v on a map of width by height, its middle moved so the map stops at
// the edge of e.
func (e Extent) On(v View, width, height int) Frame {
	w, h := float64(width), float64(height)
	whole := min(w/(e.East-e.West), h*e.Squeeze/(e.North-e.South))
	f := Frame{View: v, Width: width, Height: height, perLon: whole * math.Exp2(float64(v.Zoom))}
	f.Middle.Lon = held(v.Middle.Lon, w/f.perLon, e.West, e.East)
	// How much latitude the map holds depends on the latitude of its middle,
	// so the two are settled together.
	const settled = 12
	for range settled {
		f.perLat = f.perLon / e.squeeze(f.Middle.Lat, v.Zoom)
		f.Middle.Lat = held(v.Middle.Lat, h/f.perLat, e.South, e.North)
	}
	f.perLat = f.perLon / e.squeeze(f.Middle.Lat, v.Zoom)
	return f
}

// squeeze is how long a degree of longitude is drawn beside one of latitude.
func (e Extent) squeeze(lat float64, zoom int) float64 {
	if zoom == 0 {
		return e.Squeeze
	}
	const halfTurn = 180
	return max(leastSqueeze, math.Cos(lat*math.Pi/halfTurn))
}

// held is middle moved so that span about it lies between low and high; the
// middle of the two when span is longer.
func held(middle, span, low, high float64) float64 {
	const half = 2
	if span >= high-low {
		return (low + high) / half
	}
	return max(low+span/half, min(middle, high-span/half))
}

// Pixel is where p is drawn, from the map's top left corner.
func (f Frame) Pixel(p Place) (x, y float64) {
	const half = 2
	return float64(f.Width)/half + (p.Lon-f.Middle.Lon)*f.perLon, float64(f.Height)/half - (p.Lat-f.Middle.Lat)*f.perLat
}

// Corner is where a corner of a border is drawn.
func (f Frame) Corner(p Point) (x, y float64) { return f.Pixel(p.Place()) }

// Place is the place drawn at x, y.
func (f Frame) Place(x, y float64) Place {
	const half = 2
	return Place{f.Middle.Lon + (x-float64(f.Width)/half)/f.perLon, f.Middle.Lat - (y-float64(f.Height)/half)/f.perLat}
}

// Box is what the map holds, in units.
func (f Frame) Box() Box {
	nw, se := f.Place(0, 0), f.Place(float64(f.Width), float64(f.Height))
	w, n := nw.Units()
	e, s := se.Units()
	return Box{w, s, e, n}
}

// Dragged is the view once the map f of e has been pulled by x, y pixels.
func (e Extent) Dragged(f Frame, x, y int) View {
	const half = 2
	v := View{Middle: f.Place(float64(f.Width)/half-float64(x), float64(f.Height)/half-float64(y)), Zoom: f.Zoom}
	return e.On(v, f.Width, f.Height).View
}

// Round is the closest view of a map of width by height with all of b on it.
func (e Extent) Round(b Box, width, height int) View {
	middle := b.Middle()
	for zoom := e.MostZoom; zoom > 0; zoom-- {
		if f := e.On(View{Middle: middle, Zoom: zoom}, width, height); f.Box().Holds(b) {
			return f.View
		}
	}
	return e.Whole()
}
