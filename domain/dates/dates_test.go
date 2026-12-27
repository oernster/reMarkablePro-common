package dates

import (
	"encoding/json"
	"testing"
	"time"
)

func TestDates(t *testing.T) {
	t.Parallel()
	d := Of(time.Date(2026, time.January, 31, 23, 0, 0, 0, time.UTC))
	if got, want := d.AddMonths(1), (Date{Year: 2026, Month: time.February, Day: 28}); got != want {
		t.Errorf("a month on is %v, want %v", got, want)
	}
	if got, want := d.AddDays(1), (Date{Year: 2026, Month: time.February, Day: 1}); got != want || !got.After(d) || d.After(d) {
		t.Errorf("a day on is %v, want %v", got, want)
	}
	if got := d.AddDays(400).Since(d); got != 400 || d.Since(d.AddDays(150000)) != -150000 {
		t.Errorf("it comes %d days after", got)
	}
	if got := d.Format("2 Jan 2006"); got != "31 Jan 2026" {
		t.Errorf("written %q", got)
	}
}

// Files on readers' tablets hold dates in this form.
func TestADateAsAFileHasIt(t *testing.T) {
	t.Parallel()
	const kept = `{"Year":2026,"Month":12,"Day":22}`
	raw, err := json.Marshal(Date{Year: 2026, Month: time.December, Day: 22})
	if err != nil || string(raw) != kept {
		t.Errorf("kept as %s, %v", raw, err)
	}
}
