package reader

import (
	"testing"

	"remarkablepro-common/testkit"
)

// What the reader asked for is fetched to its end and lets the tablet sleep
// while a screen with a loop of its own, such as a notebook, takes no answers;
// they are there when it closes.
func TestNothingIsHeldAwakeByAnswersNotTaken(t *testing.T) {
	t.Parallel()
	f := newFetching()
	f.Ask(t.Context(), "Ash")
	last := testkit.PictureLink("Ash" + testkit.LastPicture)
	testkit.Eventually(t, "the last picture", func() bool { return f.web.Has(last) })
	testkit.Eventually(t, "the article let the tablet sleep", func() bool { return f.holds.Held() == 0 })
	if got := f.Took(<-f.Fetched()); got != Ready {
		t.Errorf("outcome %v", got)
	}

	r := newRig()
	a, b := Want{Link: "a"}, Want{Link: "b"}
	r.Load(t.Context(), nil, []Want{a}, []Want{b})
	testkit.Eventually(t, "the pictures let the tablet sleep", func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		return len(r.reads) == 2 && r.awake == 0
	})
	r.Took(r.next(t))
	r.Took(r.next(t))
	for _, w := range []Want{a, b} {
		if img, _ := r.At(w); img == nil {
			t.Errorf("picture %s is not at hand", w.Link)
		}
	}
}
