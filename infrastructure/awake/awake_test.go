package awake

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

type counter struct{ lines int }

func (c *counter) Printf(string, ...any) { c.lines++ }

// keeper is a Keeper writing to lines, on a clock of the test's own.
func keeper(lines *[]string, fails error) (*Keeper, *counter) {
	log := &counter{}
	k := New("app", log)
	k.write = func(line string) error { *lines = append(*lines, line); return fails }
	return k, log
}

// The tablet is asked at once and again before each asking runs out, for as
// long as any hold lasts; no longer.
func TestAHoldIsRenewedUntilTheLastRelease(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		var lines []string
		k, _ := keeper(&lines, nil)
		first, second := k.Hold(), k.Hold()
		if len(lines) != 1 || lines[0] != "app 30000000000" {
			t.Fatalf("asked %q", lines)
		}
		first()
		first() // a second release of one hold changes nothing
		time.Sleep(Length)
		synctest.Wait()
		if want := 1 + int(Length/Renew); len(lines) != want {
			t.Errorf("asked %d times, want %d", len(lines), want)
		}
		second()
		asked := len(lines)
		time.Sleep(Length)
		synctest.Wait()
		if len(lines) != asked {
			t.Errorf("asked %d times after the last release", len(lines)-asked)
		}
		k.Hold()()
		if len(lines) != asked+1 {
			t.Error("a later hold did not ask")
		}
	})
}

// A tablet that cannot be asked is said once; the work goes on.
func TestATabletThatCannotBeAsked(t *testing.T) {
	t.Parallel()
	var lines []string
	k, log := keeper(&lines, errors.New("no such file"))
	k.Hold()()
	k.Hold()()
	if len(lines) != 2 || log.lines != 1 {
		t.Errorf("asked %d times, said %d", len(lines), log.lines)
	}
}
