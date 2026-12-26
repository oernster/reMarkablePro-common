package notebooks

import (
	"os"
	"path/filepath"
	"testing"

	"remarkablepro-common/domain/ink"
	commonkit "remarkablepro-common/testkit"
)

// Each notebook has its number, which one set aside keeps; a file of WildFolio
// 1.0.0 is read as it was written.
func TestNotebooksAreKeptByNumber(t *testing.T) {
	t.Parallel()
	path := t.TempDir()
	f := ByNumber(path, &commonkit.Log{})
	if b, err := f.Read(1); err != nil || len(b.Pages) != 0 || f.Highest() != 0 {
		t.Fatalf("with none kept: %+v, %v", b, err)
	}
	if err := f.Write(9, ink.NewBook()); err != nil {
		t.Fatal(err)
	}
	const damaged, before = `{"Format":1,"State":{"Pa`, `{"Format":1,"State":{"At":0,"Pages":[{"Paper":0,"On":0,"Layers":[{"Strokes":[{"Pen":0,"Hue":0,"Points":[1000,2000,42]}]}]}]}}`
	for name, text := range map[string]string{"12.json": damaged, "3.json": before, "notes.txt": ""} {
		if err := os.WriteFile(filepath.Join(path, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if b, err := f.Read(3); err != nil || len(b.Pages) != 1 || b.Pages[0].Layers[0].Strokes[0].Points[0].X != 100 {
		t.Errorf("read %+v, %v", b, err)
	}
	if _, err := f.Read(12); err == nil || f.Highest() != 12 {
		t.Errorf("a damaged one: %v with the highest %d", err, f.Highest())
	}
	if err := f.Remove(9); err != nil {
		t.Error(err)
	}
	if b, err := f.Read(9); err != nil || len(b.Pages) != 0 {
		t.Errorf("removed it is %+v, %v", b, err)
	}
}
