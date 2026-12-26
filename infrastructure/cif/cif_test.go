package cif

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// salt is a cell as the open database writes one: its symmetry in a column with its
// own number, its atoms' columns in another order than usual.
const salt = `#------
# All data on this site have been placed in the public domain by the
# contributors.
#
data_1234567
loop_
_publ_author_name
'J\"urgens, A.'
'Writer, B.'
_journal_year                    1950
_symmetry_space_group_name_H-M   'F m -3 m'
_cell_angle_alpha 90
_cell_angle_beta 90
_cell_angle_gamma 90
_cell_length_a 5.6402(2)
_cell_length_b 5.6402(2)
_cell_length_c 5.6402(2)
_cod_database_code               1234567
loop_
_symmetry_equiv_pos_site_id
_symmetry_equiv_pos_as_xyz
1 x,y,z
2 'x, y+1/2, z+1/2'
3 x+1/2,-y,z+0.5
4 X+1/2,y+1/2,z
loop_
_atom_site_label
_atom_site_type_symbol
_atom_site_fract_x
_atom_site_fract_y
_atom_site_fract_z
_atom_site_occupancy
_atom_site_calc_flag
T1 Na1+ 0 0 0 0.75(2) d
T1 K1+ 0 0 0 0.25(2) d
Cl1 ? 0.5 0.5 1/2 . d
H1 H1+ -1. -1. -1. 0.1833(33) dum
`

// A file gives its record, its cell and every place its symmetry leads to once, with
// how full it is. An atom whose place is not known is left out.
func TestAFileIsRead(t *testing.T) {
	t.Parallel()
	e, err := Read(strings.ReplaceAll(salt, "\n", "\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	if e.Number != "1234567" || e.Year != "1950" || e.Group != "F m -3 m" || !slices.Equal(e.Authors, []string{"Jürgens, A.", "Writer, B."}) {
		t.Errorf("its record is %s of %s by %q, %s", e.Number, e.Year, e.Authors, e.Group)
	}
	if got := e.Cell.Edges[2].String() + " " + e.Cell.Angles[1].String(); got != "564.02 90" {
		t.Errorf("its cell is %s", got)
	}
	held := map[string]float64{}
	for _, a := range e.Cell.Atoms {
		held[a.Element] += a.Fills()
	}
	if len(e.Cell.Atoms) != 12 || held["Na"] != 3 || held["K"] != 1 || held["Cl"] != 4 || held["H"] != 0 {
		t.Errorf("its atoms are %+v", e.Cell.Atoms)
	}
}

// Its symmetry may stand in one column without quotes and its numbers be left out.
func TestSymmetryWithoutQuotes(t *testing.T) {
	t.Parallel()
	head, _, _ := strings.Cut(salt, "loop_\n_symmetry")
	_, foot, _ := strings.Cut(salt, "4 X+1/2,y+1/2,z\n")
	e, err := Read(head + "loop_\n_space_group_symop_operation_xyz\nx, y, z\n2 x, y+1/2, z+1/2\n" + foot)
	if err != nil || len(e.Cell.Atoms) != 6 {
		t.Errorf("%d atoms, %v", len(e.Cell.Atoms), err)
	}
}

func TestWhatIsRefused(t *testing.T) {
	t.Parallel()
	for name, of := range map[string]struct{ from, to string }{
		"no notice":                 {"public domain", "journal"},
		"one for scientists":        {"#\ndata", "# may be used within the scientific\n# community\ndata"},
		"no edge":                   {"length_c 5.6402(2)", "length_c ?"},
		"no angle":                  {"beta 90", "beta ?"},
		"no atoms":                  {"_atom_site_fract_x", "_atom_site_x"},
		"a place filled by nothing": {"0.75(2)", "none"},
	} {
		_, err := Read(strings.Replace(salt, of.from, of.to, 1))
		if err == nil {
			t.Errorf("%s is taken", name)
		}
		if free := name == "no notice" || name == "one for scientists"; free != errors.Is(err, ErrNotFree) {
			t.Errorf("%s says %v", name, err)
		}
	}
}
