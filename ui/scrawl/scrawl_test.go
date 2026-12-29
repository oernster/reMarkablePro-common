package scrawl

import (
	"testing"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/testkit"
)

// Words leave as many strokes as the hand takes for them.
func TestWordsLeaveInk(t *testing.T) {
	t.Parallel()
	n := notebook.NewKit(nil, func(notebook.Tools) {}, &testkit.Log{}).Jot(nil)
	const words = "a clean snap"
	Says(n, words, 100, 300)
	lines, _ := Lines(words)
	if got := len(n.Page().Layer().Strokes); got != len(lines) || got == 0 {
		t.Errorf("%d strokes for %d", got, len(lines))
	}
}
