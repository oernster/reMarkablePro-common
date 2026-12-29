package atlas_test

import (
	"testing"

	. "remarkablepro-common/application/atlas"
	"remarkablepro-common/testkit/atlaskit/small"
)

// A thing is found by a further name after those found by their own, each once: by a name that its row
// shows anyway before one that the row has to say. One that leads comes first by whichever name.
func TestFurtherNames(t *testing.T) {
	t.Parallel()
	d := small.Further(func(all []Findable[small.Page]) {
		for i := range all {
			switch all[i].Name {
			case "Mercury":
				all[i].Further = []Further{{Name: "Venera", Says: "Venera in Russian"}, {Name: "Venus once"}}
			case "Earth":
				all[i].Further, all[i].Leads = []Further{{Name: "Vessel"}}, true
			}
		}
	})
	same(t, "what is found", names(d.Find("ve").Rows), "Earth, Venus, Mercury")
	same(t, "what is not", names(d.Find("vex").Rows), "")
	same(t, "what its row says", d.Find("venera").Rows[0].Under[:17], "Venera in Russian")
}

func names(rows []Listed) string {
	var out string
	for i, r := range rows {
		if i > 0 {
			out += ", "
		}
		out += r.Name
	}
	return out
}
