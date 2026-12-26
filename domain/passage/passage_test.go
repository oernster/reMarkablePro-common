package passage

import "testing"

func TestSentencesFollowOneAnother(t *testing.T) {
	t.Parallel()
	p := Passage{Sentences: []string{"One thing.", "Another."}}
	if p.Text() != "One thing. Another." {
		t.Errorf("%q", p.Text())
	}
}
