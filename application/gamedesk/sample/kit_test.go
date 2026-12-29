package sample_test

import (
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/testkit/deskkit"
)

func TestAKitRunsAnApp(t *testing.T) {
	t.Parallel()
	k := sample.New[deskkit.Sticks, deskkit.ToyState]()
	toy := deskkit.NewToy(k, deskkit.ToySet())
	k.Chooses(sample.On(gamedesk.SeatGuest, 1))
	k.Does(sample.On(deskkit.Take, 3), sample.On(deskkit.Take, 2))
	if k.Text() != "32" || k.Ends().Winner != sample.Going || toy.Page() != gamedesk.Play {
		t.Errorf("%q, %+v", k.Text(), k.Ends())
	}
	k.Passes(time.Hour) // no clock runs
	k.Does(sample.On(deskkit.Take, 2))
	if k.Ends().Winner != 0 {
		t.Errorf("%+v", k.Ends())
	}
	k.Does(sample.On(gamedesk.Start, deskkit.Timed))
	k.Passes(time.Minute)
	if got := k.Clock.Now(); !got.Equal(sample.New[int, int]().Clock.Now().Add(time.Hour + time.Minute)) {
		t.Errorf("the clock is at %v", got)
	}
	if a, b := k.Deps().Seed(), k.Deps().Seed(); a == 0 || b == 0 {
		t.Error("chance gives nothing")
	}
}
