package statefile

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type state struct {
	Name  string
	Count int
}

const format = 3

func TestAStateIsKeptWhole(t *testing.T) {
	t.Parallel()
	f := New[state](filepath.Join(t.TempDir(), "made", "state.json"), format)
	if st, err := f.Read(); err != nil || st != (state{}) {
		t.Fatalf("with no file: %+v, %v", st, err)
	}
	want := state{"Vega", 14}
	if err := f.Write(want); err != nil {
		t.Fatal(err)
	}
	if got, err := f.Read(); err != nil || got != want {
		t.Errorf("read back %+v, %v", got, err)
	}
}

// A state that cannot be read is said and moved aside, never written over.
func TestAStateThatCannotBeReadIsMovedAside(t *testing.T) {
	t.Parallel()
	for name, text := range map[string]string{"damaged": "{", "another format": `{"Format": 99, "State": {"Name": "x"}}`} {
		path := filepath.Join(t.TempDir(), "state.json")
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		f := New[state](path, format)
		st, err := f.Read()
		if err == nil || st != (state{}) || name == "another format" && !errors.Is(err, ErrFormat) {
			t.Errorf("%s: %+v, %v", name, st, err)
		}
		if err := f.Write(state{}); err != nil {
			t.Fatal(err)
		}
		if aside, err := os.ReadFile(path + AsideExt); err != nil || string(aside) != text {
			t.Errorf("%s: set aside %q, %v", name, aside, err)
		}
	}
}

// One set aside before is never written over by the next.
func TestEachIsSetAsideBesideTheLast(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "state.json")
	f := New[state](path, format)
	for _, text := range []string{"{", "[", "("} {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Read(); err == nil {
			t.Errorf("%q is read", text)
		}
	}
	for name, text := range map[string]string{AsideExt: "{", AsideExt + "2": "[", AsideExt + "3": "("} {
		if kept, err := os.ReadFile(path + name); err != nil || string(kept) != text {
			t.Errorf("%s holds %q, %v", name, kept, err)
		}
	}
}

func TestAStateThatCannotBeWrittenIsSaid(t *testing.T) {
	t.Parallel()
	if err := New[func()](filepath.Join(t.TempDir(), "state.json"), format).Write(nil); err == nil {
		t.Error("a function was written")
	}
}
