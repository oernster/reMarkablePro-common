package pinned

import (
	"archive/zip"
	"bytes"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"remarkablepro-common/testkit"
)

const words = "the file"

func archived(t *testing.T, name string) string {
	t.Helper()
	var out bytes.Buffer
	z := zip.NewWriter(&out)
	f, err := z.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte(words)); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestAFileIsReadFromWhereItIs(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "a.txt"), []byte(words), 0o600); err != nil {
		t.Fatal(err)
	}
	plain, _ := testkit.Serve(t, http.StatusOK, words)
	packed, _ := testkit.Serve(t, http.StatusOK, archived(t, "a.txt"))
	for name, c := range map[string]struct{ address, folder string }{
		"a folder": {"", folder}, "an address": {plain.URL, ""}, "an archive": {packed.URL + "/a" + zipped, ""},
	} {
		s := Source{Name: "a.txt", Address: c.address, Sum: Sum([]byte(words))}
		body, err := s.Read(t.Context(), c.folder)
		if err != nil || Check(s.Name, s.Sum, body) != nil {
			t.Errorf("from %s: %q, %v", name, body, err)
		}
	}
	if err := Check("a.txt", Sum([]byte(words)), []byte("another")); !errors.Is(err, ErrChanged) {
		t.Errorf("another version: %v", err)
	}
}

func TestAFileThatCannotBeHad(t *testing.T) {
	t.Parallel()
	gone, _ := testkit.Serve(t, http.StatusNotFound, "")
	broken, _ := testkit.Serve(t, http.StatusOK, "no archive")
	other, _ := testkit.Serve(t, http.StatusOK, archived(t, "b.txt"))
	for name, address := range map[string]string{
		"no such page": gone.URL, "no archive": broken.URL + "/a" + zipped, "not in the archive": other.URL + "/a" + zipped,
		"no address": ":", "no server": "http://127.0.0.1:1",
	} {
		if _, err := (Source{Name: "a.txt", Address: address}).Read(t.Context(), ""); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
