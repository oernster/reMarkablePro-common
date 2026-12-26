package rings

import (
	"encoding/json"
	"fmt"
	"math"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/infrastructure/pinned"
)

// File is a published GeoJSON file as downloaded with the SHA-256 it must have.
type File struct {
	Name, Sum string
	Body      []byte
}

// Feature is one thing a file has on its map with what it says of it: P names
// the properties wanted.
type Feature[P any] struct {
	Properties P
	Geometry   Geometry
}

// Geometry is where a feature is, a polygon or several.
type Geometry struct {
	Type        string
	Coordinates json.RawMessage
}

// Features reads f once its sum has been checked.
func Features[P any](f File) ([]Feature[P], error) {
	if err := pinned.Check(f.Name, f.Sum, f.Body); err != nil {
		return nil, err
	}
	var c struct{ Features []Feature[P] }
	if err := json.Unmarshal(f.Body, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", f.Name, err)
	}
	return c.Features, nil
}

type polygon [][][]float64

// polygons are the shape's pieces, each its outline then its holes.
func (g Geometry) polygons() ([]polygon, error) {
	if g.Type == "Polygon" {
		var p polygon
		err := json.Unmarshal(g.Coordinates, &p)
		return []polygon{p}, err
	}
	var all []polygon
	err := json.Unmarshal(g.Coordinates, &all)
	return all, err
}

// fewestCorners make a ring with land inside it.
const fewestCorners = 3

// Table gives each different ring one number. Its zero value holds none.
type Table struct {
	rings  geography.Rings
	number map[string]int
}

// Rings are all of them in the order of their numbers.
func (t *Table) Rings() geography.Rings { return t.rings }

// Add puts g's rings on the grid and answers their numbers. A piece too small
// for the grid leaves nothing.
func (t *Table) Add(g Geometry) ([]int, error) {
	pieces, err := g.polygons()
	if err != nil {
		return nil, err
	}
	if t.number == nil {
		t.number = map[string]int{}
	}
	var out []int
	for _, piece := range pieces {
		for _, line := range piece {
			corners := onGrid(line)
			if len(corners) < fewestCorners {
				continue
			}
			key := fmt.Sprint(corners)
			n, known := t.number[key]
			if !known {
				n = len(t.rings)
				t.number[key] = n
				t.rings = append(t.rings, geography.NewRing(corners))
			}
			out = append(out, n)
		}
	}
	return out, nil
}

// Collect adds the rings of every feature of f that is wanted, such as each of the
// larger lakes. It answers their numbers.
func Collect[P any](t *Table, f File, wanted func(P) bool) ([]int, error) {
	features, err := Features[P](f)
	if err != nil {
		return nil, err
	}
	var out []int
	for _, it := range features {
		if !wanted(it.Properties) {
			continue
		}
		of, err := t.Add(it.Geometry)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
		out = append(out, of...)
	}
	return out, nil
}

// onGrid is line on the map's grid, a corner that falls on the one before it
// left out, its last corner not the same as its first.
func onGrid(line [][]float64) []geography.Point {
	var out []geography.Point
	for _, c := range line {
		p := geography.Point{X: snap(c[0]), Y: snap(c[1])}
		if len(out) == 0 || out[len(out)-1] != p {
			out = append(out, p)
		}
	}
	for len(out) > 1 && out[0] == out[len(out)-1] {
		out = out[:len(out)-1]
	}
	return out
}

func snap(degrees float64) int16 { return int16(math.Round(degrees * geography.UnitsPerDegree)) }
