package sources

import (
	"context"
	"errors"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"
)

// Each sentence is held to the words at its address or where those are; one that cannot be is
// counted for an eye. A page that cannot be had and a sentence it lacks are told by their names.
func TestThePagesOfTheSources(t *testing.T) {
	t.Parallel()
	on := func(address string, sentences ...string) cited.Words {
		return cited.Words{Sentences: sentences, From: cited.Source{Address: address}}
	}
	h := Holding{From: shelf{"a/words": []byte("<p>One stands. Two stand.</p>"), "file/words": []byte("%PDF"), "scan/words": []byte("<p>Threc.</p>")}}
	by := Reading{
		Refuse: []string{"closed"},
		At: func(address string) (string, error) {
			if address == "nowhere" {
				return "", errors.New("no such paper")
			}
			return address + "/words", nil
		},
		Misread: func(address string) bool { return address == "scan" },
	}
	told, err := h.Pages(context.Background(), map[string]cited.Words{
		"a": on("a", "One stands.", "Two stand."), "b": on("closed/1", "Unseen."), "c": on("file", "Unread."), "d": on("scan", "Three."),
	}, by)
	if err != nil || told != "2 sentences stand in their pages; 3 are for an eye to read" {
		t.Errorf("%q, %v", told, err)
	}
	for of, want := range map[cited.Source]string{{Address: "a"}: `"Four stand."`, {Address: "gone"}: "nothing is at gone/words", {Address: "nowhere"}: "no such paper"} {
		if _, err := h.Pages(context.Background(), map[string]cited.Words{"thing": on(of.Address, "Four stand.")}, by); err == nil || !strings.Contains(err.Error(), want) || !strings.HasPrefix(err.Error(), "thing") {
			t.Errorf("%s is answered with %v", of.Address, err)
		}
	}
}
