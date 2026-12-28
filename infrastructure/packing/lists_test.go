package packing

import (
	"errors"
	"testing"
	"testing/fstest"
)

// A list is read; one that is missing or is no list is a failure of the app's own data.
func TestAListIsRead(t *testing.T) {
	wrong := errors.New("not the data")
	in := fstest.MapFS{"good.json": {Data: []byte("[1,2]")}, "bad.json": {Data: []byte("[1,")}}
	var got []int
	if err := List(in, "good.json", &got, wrong); err != nil || len(got) != 2 {
		t.Errorf("it is %v, %v", got, err)
	}
	for _, name := range []string{"bad.json", "none.json"} {
		if err := List(in, name, &got, wrong); !errors.Is(err, wrong) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
