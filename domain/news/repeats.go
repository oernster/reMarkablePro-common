package news

import (
	"strings"
	"time"
)

// RepeatWindow is how close together two stories of one title are published
// to be one story. Measured 2026-12-26: a video and an article telling one
// story came 11 hours apart; a programme's episodes, which share its name,
// came seven days apart.
const RepeatWindow = 12 * time.Hour

// Told remembers the stories already shown, so that none is shown twice. The
// zero Told remembers nothing and is ready to use.
type Told struct {
	links, descriptions map[string]bool
	titles              map[string][]time.Time
}

// Repeats reports whether h tells a story already told: one with its link
// or its description, else one with its title inside RepeatWindow. Capitals and spacing
// make no difference to words; words a feed left out match nothing. A story
// that is no repeat is remembered.
func (t *Told) Repeats(h Headline) bool {
	link, description, title := strings.TrimSpace(h.Link), plain(h.Description), plain(h.Title)
	if t.links[link] || t.descriptions[description] || t.titled(title, h.Published) {
		return true
	}
	if t.links == nil {
		t.links, t.descriptions, t.titles = map[string]bool{}, map[string]bool{}, map[string][]time.Time{}
	}
	if link != "" {
		t.links[link] = true
	}
	if description != "" {
		t.descriptions[description] = true
	}
	if title != "" {
		t.titles[title] = append(t.titles[title], h.Published)
	}
	return false
}

func (t *Told) titled(title string, at time.Time) bool {
	for _, told := range t.titles[title] {
		if at.Sub(told).Abs() < RepeatWindow {
			return true
		}
	}
	return false
}

// plain is words in small letters with single spaces.
func plain(words string) string {
	return strings.Join(strings.Fields(strings.ToLower(words)), " ")
}
