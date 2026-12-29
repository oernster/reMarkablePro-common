package gamedesk

import "remarkablepro-common/domain/played"

// Unfit is why no game can start with these in its seats, empty where one can. A rated game is between people with
// names, no two of them the same.
func Unfit(of []played.Seat, rated bool) string {
	var guests, machines int
	twice, seen := false, map[int]bool{}
	for _, s := range of {
		switch s.Who {
		case played.Guest:
			guests++
		case played.Machine:
			machines++
		case played.Named:
			twice = twice || seen[s.Player]
			seen[s.Player] = true
		}
	}
	switch {
	case machines > 0 && guests+len(seen) == 0:
		if len(of) > 2 {
			return "The computer cannot play alone. Choose who plays with it."
		}
		return "The computer plays one side only. Choose who plays the other."
	case !rated:
	case guests > 0:
		return "A guest cannot play a rated game. Choose Casual or a name."
	case machines > 0:
		return "The computer plays no rated games. Choose Casual or a name."
	case twice:
		return "Nobody can play both sides of a rated game. Choose Casual or another name."
	}
	return ""
}
