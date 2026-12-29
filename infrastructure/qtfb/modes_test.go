package qtfb

import (
	"errors"
	"slices"
	"testing"
	"time"
)

// besides are lanes on a clock the test turns, with what went down each and which were shut.
type besides struct {
	modes
	at           time.Time
	down, closed []int
	refuses      error
	fails        error
}

func newBesides() *besides {
	b := &besides{at: time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)}
	opened := 0
	b.modes = modes{
		open: func() (int, error) { opened++; return opened, b.refuses },
		send: func(fd int, _ []byte) error { b.down = append(b.down, fd); return b.fails },
		shut: func(fd int) { b.closed = append(b.closed, fd) },
		now:  func() time.Time { return b.at },
	}
	return b
}

func TestAModeGoesWhereAppLoadIsReading(t *testing.T) {
	t.Parallel()
	b := newBesides()
	for _, waits := range []time.Duration{0, deafFor / 2, deafFor, 0, 0, 0, deafFor * 2} {
		b.at = b.at.Add(waits)
		if err := b.ask(true); err != nil {
			t.Fatal(err)
		}
	}
	// The second came while the first was deaf; the sixth found all of them so and took the first.
	if want := []int{1, 2, 1, 2, 3, 1, 1}; !slices.Equal(b.down, want) {
		t.Errorf("modes went down %v, want %v", b.down, want)
	}
}

func TestALaneThatFailsIsLetGo(t *testing.T) {
	t.Parallel()
	b := newBesides()
	b.fails = errors.New("gone")
	if err := b.ask(true); !errors.Is(err, b.fails) || len(b.lanes) != 0 || !slices.Equal(b.closed, []int{1}) {
		t.Errorf("answered %v, lanes %v, shut %v", err, b.lanes, b.closed)
	}
	b.refuses = errors.New("refused")
	if err := b.ask(true); !errors.Is(err, b.refuses) || len(b.lanes) != 0 {
		t.Errorf("answered %v, lanes %v", err, b.lanes)
	}
}
