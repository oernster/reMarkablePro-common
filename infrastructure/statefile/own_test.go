package statefile

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, path, words string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(words), 0o600); err != nil {
		t.Fatal(err)
	}
}

func has(t *testing.T, path, words string) {
	t.Helper()
	if got, err := os.ReadFile(path); err != nil || string(got) != words {
		t.Errorf("%s has %q, %v", filepath.Base(path), got, err)
	}
}

// What is damaged goes aside and a new file stands in its place.
func TestWhatIsOwnIsNeverLost(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "own.json")
	put(t, path, "damaged")
	own := NewOwn[int](path, 1)
	if _, err := own.Read(); err == nil {
		t.Fatal("it is read")
	}
	if err := own.Write(3); err != nil {
		t.Fatal(err)
	}
	has(t, path+AsideExt, "damaged")
	if n, err := own.Read(); n != 3 || err != nil {
		t.Errorf("read back as %d, %v", n, err)
	}
}

// One that can be neither read nor moved aside is never written over.
func TestAFileInTheWay(t *testing.T) {
	t.Parallel()
	const longest = 255 // letters a name may have; with the end put to it, it has more
	path := filepath.Join(t.TempDir(), strings.Repeat("c", longest-len(AsideExt)+1))
	put(t, path, "damaged")
	own := NewOwn[int](path, 1)
	if _, err := own.Read(); err == nil {
		t.Fatal("it is read")
	}
	if err := own.Write(1); !errors.Is(err, ErrInTheWay) {
		t.Errorf("writing over it: %v", err)
	}
	has(t, path, "damaged")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := own.Write(1); errors.Is(err, ErrInTheWay) {
		t.Errorf("once it is gone: %v", err)
	}
}

// One that could not be read for a while is moved aside whole, although it could be read by the next save.
func TestAFileUnreadForAWhile(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "own.json")
	if err := NewOwn[int](path, 1).Write(7); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	late := NewOwn[int](path, 1)
	late.unread = true // as a read that failed leaves it where the file could not be moved
	if err := late.Write(8); err != nil {
		t.Fatal(err)
	}
	has(t, path+AsideExt, string(before))
}
