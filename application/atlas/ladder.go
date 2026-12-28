package atlas

// Ladder is how far a tap goes, finer for the small, so that either limit of a setting is a few
// taps away. Each part of it is up to which setting it holds, then how far a tap goes there; the
// last holds for all beyond it too.
type Ladder [][2]int

// After is the setting one tap on from v, down where way is below 0: always a whole number of
// steps from 0, whatever v was.
func (l Ladder) After(v, way int) int {
	if v < 0 || v == 0 && way < 0 {
		return -l.After(-v, -way)
	}
	by := l[len(l)-1][1]
	for _, part := range l {
		if v < part[0] || v == part[0] && way < 0 {
			by = part[1]
			break
		}
	}
	if way < 0 {
		return (v - 1) / by * by
	}
	return (v/by + 1) * by
}
