// Package cif reads the files of the Crystallography Open Database (CIF, the form
// crystallographers publish a crystal in): the edges and angles of its cell, every
// place its atoms have by its symmetry, how full each is and who published it. A
// file is read only where its own notice puts it in the public domain with nothing
// narrower beside it. Only the commands that make an app's data use it, never an
// app.
package cif

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/text/unicode/norm"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/solid"
)

// What stops a file being read.
var (
	ErrNotFree = errors.New("a crystal's file that is not free to use")
	ErrFile    = errors.New("not a crystal's file")
)

// Entry is what a file says: its number at the database, who published it and
// when, the crystal's symmetry and its cell.
type Entry struct {
	Number, Year, Group string
	Authors             []string // as the file writes them
	Cell                solid.Cell
}

// free is what the database writes over a file that anybody may use. Some others
// say that they are for scientists alone.
const free = "All data on this site have been placed in the public domain by the\n# contributors."

var (
	narrower = regexp.MustCompile(`(?i)scientific\s+(#\s*)?community`)
	field    = regexp.MustCompile(`(?m)^(_\S+)[ \t]+('[^'\n]*'|"[^"\n]*"|\S+)`)
	part     = regexp.MustCompile(`([-+]?)([xyz]|\d+/\d+|[\d.]+)`)
	loose    = regexp.MustCompile(`\(\d+\)`) // how far off the last digits may be
	// symbolOf is the element at the head of an atom's label or its kind.
	symbolOf = regexp.MustCompile(`^[A-Z][a-z]?`)
	// spread are the words of a line, those in quotes as one.
	spread = regexp.MustCompile(`'[^']*'|"[^"]*"|\S+`)
	// numbered is a line of symmetry that begins with its own number.
	numbered = regexp.MustCompile(`^\d+$`)
	// accented is a letter with its accent written before it.
	accented = regexp.MustCompile("\\\\([\"'^`~])([A-Za-z])")
)

// The names of the columns read, with an older one after a newer.
var (
	symmetry = []string{"_space_group_symop_operation_xyz", "_symmetry_equiv_pos_as_xyz"}
	group    = []string{"_symmetry_space_group_name_H-M", "_space_group_name_H-M_alt"}
)

const (
	author = "_publ_author_name"
	siteX  = "_atom_site_fract_x"
	// dummy is a line of atoms whose places are not known.
	dummy = "dum"
	toPM  = 2 // powers of ten from ångströms to picometres
)

// Read reads a file whatever the shape of its cell and the order of its columns.
func Read(file string) (e Entry, err error) {
	file = strings.ReplaceAll(file, "\r", "")
	if !strings.Contains(file, free) || narrower.MatchString(file) {
		return e, ErrNotFree
	}
	file = loose.ReplaceAllString(file, "")
	has := map[string]string{}
	for _, m := range field.FindAllStringSubmatch(file, -1) {
		has[m[1]] = strings.Trim(m[2], `'"`)
	}
	e.Number, e.Year = has["_cod_database_code"], has["_journal_year"]
	for _, name := range group {
		if e.Group == "" {
			e.Group = has[name]
		}
	}
	for _, row := range looped(file, author) {
		e.Authors = append(e.Authors, lettered(row[author]))
	}
	c := &e.Cell
	for i, edge := range []string{"a", "b", "c"} {
		of, err := figures.Parse(has["_cell_length_"+edge])
		if err != nil {
			return e, fmt.Errorf("edge %s: %w", edge, err)
		}
		c.Edges[i] = of.Shift(toPM)
	}
	for i, angle := range []string{"alpha", "beta", "gamma"} {
		if c.Angles[i], err = figures.Parse(has["_cell_angle_"+angle]); err != nil {
			return e, fmt.Errorf("angle %s: %w", angle, err)
		}
	}
	c.Atoms, err = atoms(file)
	return e, err
}

// lettered is a name with its accents on their letters.
func lettered(name string) string {
	marks := map[string]string{`"`: "\u0308", "'": "\u0301", "^": "\u0302", "`": "\u0300", "~": "\u0303"}
	return accented.ReplaceAllStringFunc(name, func(s string) string {
		m := accented.FindStringSubmatch(s)
		return norm.NFC.String(m[2] + marks[m[1]])
	})
}

// atoms are the places of a file's atoms, each turned by every line of its
// symmetry; one place is one however many lines lead to it.
func atoms(file string) (all []solid.Atom, err error) {
	ways := waysOf(file)
	for _, row := range looped(file, siteX) {
		if row["_atom_site_calc_flag"] == dummy {
			continue
		}
		a := solid.Atom{Element: symbolOf.FindString(row["_atom_site_label"])}
		if kind := symbolOf.FindString(row["_atom_site_type_symbol"]); kind != "" {
			a.Element = kind
		}
		if full := row["_atom_site_occupancy"]; !slices.Contains(unsaid, full) && parted(full) != 1 {
			if a.Part = parted(full); a.Part <= 0 {
				return nil, fmt.Errorf("%w: %s fills %s of a place", ErrFile, a.Element, full)
			}
		}
		at := [3]float64{parted(row[siteX]), parted(row["_atom_site_fract_y"]), parted(row["_atom_site_fract_z"])}
		for _, way := range ways {
			for i, sum := range way {
				a.At[i] = wrapped(added(sum, at))
			}
			if !slices.ContainsFunc(all, func(b solid.Atom) bool { return b.Element == a.Element && same(b.At, a.At) }) {
				all = append(all, a)
			}
		}
	}
	if len(all) == 0 {
		return nil, fmt.Errorf("%w: a crystal with no atoms", ErrFile)
	}
	slices.SortStableFunc(all, func(a, b solid.Atom) int { return strings.Compare(a.Element, b.Element) })
	return all, nil
}

// unsaid is what stands for a figure that a file does not give.
var unsaid = []string{"", ".", "?"}

// waysOf are the lines of a file's symmetry, three sums to each.
func waysOf(file string) (ways [][]string) {
	const sums = 3
	for _, name := range symmetry {
		for _, row := range looped(file, name) {
			if way := strings.Split(strings.ReplaceAll(strings.ToLower(row[name]), " ", ""), ","); len(way) == sums {
				ways = append(ways, way)
			}
		}
		if len(ways) > 0 {
			break
		}
	}
	return ways
}

// looped are the rows of the table of a file that has a column of that name, each by
// the names of its columns.
func looped(file, name string) (out []map[string]string) {
	var names []string
	in := false
	for _, line := range strings.Split(file, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "loop_":
			names, in = nil, true
			continue
		case in && strings.HasPrefix(line, "_"):
			names = append(names, strings.Fields(line)[0])
			continue
		}
		if line == "" || line[0] == '#' || line[0] == '_' || line[0] == ';' {
			in, names = false, nil
			continue
		}
		in = false // its columns are all named
		words := spread.FindAllString(line, -1)
		if !slices.Contains(names, name) {
			continue
		}
		if len(names) == 1 && len(words) > 1 { // one column, whose words were not put in quotes
			if numbered.MatchString(words[0]) {
				words = words[1:]
			}
			words = []string{strings.Join(words, "")}
		}
		if len(words) != len(names) {
			continue
		}
		row := map[string]string{}
		for i, n := range names {
			row[n] = strings.Trim(words[i], `'"`)
		}
		out = append(out, row)
	}
	return out
}

// parted is a number that may be written as a fraction.
func parted(text string) float64 {
	over, under, ok := strings.Cut(text, "/")
	a, _ := strconv.ParseFloat(over, 64)
	if ok {
		b, _ := strconv.ParseFloat(under, 64)
		return a / b
	}
	return a
}

// added is a sum such as -x+y+1/3 at a place.
func added(sum string, at [3]float64) (total float64) {
	for _, m := range part.FindAllStringSubmatch(sum, -1) {
		v := 0.0
		if i := strings.Index("xyz", m[2]); i >= 0 {
			v = at[i]
		} else {
			v = parted(m[2])
		}
		if m[1] == "-" {
			v = -v
		}
		total += v
	}
	return total
}

const hair = 1e-3 // how alike two places are that a file writes to four digits

// wrapped is a part of an edge brought between 0 and 1.
func wrapped(v float64) float64 {
	v -= math.Floor(v)
	if 1-v < hair {
		return 0
	}
	return v
}

func same(a, b [3]float64) bool {
	for i := range a {
		if d := math.Abs(a[i] - b[i]); d > hair && 1-d > hair {
			return false
		}
	}
	return true
}
