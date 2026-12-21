package jsonkey

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func read(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]any{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("%s is not JSON: %v", path, err)
	}
	return out
}

func TestOneKeyIsSetAndTheRestKept(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(p, []byte(`{"comment": "kept", "pick": "old"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Set(p, "pick", []string{"new"}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	got := read(t, p)
	if got["comment"] != "kept" {
		t.Errorf("the other key became %v", got["comment"])
	}
	if pick, _ := got["pick"].([]any); len(pick) != 1 || pick[0] != "new" {
		t.Errorf("pick is %v", got["pick"])
	}
}

func TestAMissingFileIsMadeFolderAndAll(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), "app", "settings.json")
	if err := Set(p, "pick", "one"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if got := read(t, p); len(got) != 1 || got["pick"] != "one" {
		t.Errorf("the new file holds %v", got)
	}
}

func TestAFileThatCannotBeUsedIsAnErrorAndLeftAlone(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	notObject := filepath.Join(dir, "list.json")
	if err := os.WriteFile(notObject, []byte(`[1]`), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"not an object": notObject,
		"a folder":      dir,
	}
	for name, p := range cases {
		err := Set(p, "pick", "one")
		if err == nil || !strings.Contains(err.Error(), p) {
			t.Errorf("%s: got %v, want an error naming the file", name, err)
		}
	}
	if raw, _ := os.ReadFile(notObject); string(raw) != `[1]` {
		t.Errorf("the file was changed to %s", raw)
	}
	if err := Set(filepath.Join(dir, "x.json"), "pick", func() {}); err == nil {
		t.Error("a value JSON cannot hold was written")
	}
}

// TestSeveralKeysAreSetTogetherAndTheRestKept sets two keys in one write; a
// value that cannot be encoded leaves the file as it was.
func TestSeveralKeysAreSetTogetherAndTheRestKept(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"kept": 1, "placeName": "Old"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := SetAll(path, map[string]any{"placeName": "Sample Town", "latitude": 1.5}); err != nil {
		t.Fatal(err)
	}
	got := read(t, path)
	if got["kept"] != 1.0 || got["placeName"] != "Sample Town" || got["latitude"] != 1.5 {
		t.Errorf("file holds %v", got)
	}
	before, _ := os.ReadFile(path)
	if err := SetAll(path, map[string]any{"placeName": "Next", "bad": make(chan int)}); err == nil {
		t.Error("a value that cannot be encoded was written")
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Errorf("the file changed to %s", after)
	}
}
