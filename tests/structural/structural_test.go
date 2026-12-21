// Package structural runs the shared guards (package archtest) over this
// module's own tree.
package structural

import (
	"path/filepath"
	"testing"

	"remarkablepro-common/archtest"
)

func TestTheTreeKeepsEveryInvariant(t *testing.T) {
	t.Parallel()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	archtest.Check(t, root, archtest.Common)
}
