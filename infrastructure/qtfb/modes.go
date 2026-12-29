package qtfb

import (
	"slices"
	"time"
)

const (
	// deafFor is how long AppLoad reads nothing from the connection that asked for a refresh mode: it
	// sleeps a second (read in the source of 0.6.0, seen in the tablet's journal), with room to wake.
	deafFor = 1100 * time.Millisecond
	// mostLanes is enough for a pen put down, a page left and a pen put down again within that time.
	mostLanes = 3
)

// modes asks for refresh modes by connections beside the one the frames go by, each of which AppLoad
// reads on its own. Asked on the frames' own, a frame after a mode waited a second to be shown.
type modes struct {
	open  func() (fd int, err error)
	send  func(fd int, message []byte) error
	shut  func(fd int)
	now   func() time.Time
	lanes []lane
}

// lane is a connection that carries nothing but refresh modes.
type lane struct {
	fd   int
	hear time.Time // when AppLoad reads it again
}

// ask sends a mode down a lane AppLoad is reading, opening one where there is none. With no more to
// open it takes the one read soonest, so modes still arrive in turn.
func (m *modes) ask(quick bool) error {
	at := 0
	for i, l := range m.lanes {
		if l.hear.Before(m.lanes[at].hear) {
			at = i
		}
	}
	if len(m.lanes) == 0 || m.lanes[at].hear.After(m.now()) && len(m.lanes) < mostLanes {
		fd, err := m.open()
		if err != nil {
			return err
		}
		at, m.lanes = len(m.lanes), append(m.lanes, lane{fd: fd})
	}
	if err := m.send(m.lanes[at].fd, encodeMode(quick)); err != nil {
		m.shut(m.lanes[at].fd)
		m.lanes = slices.Delete(m.lanes, at, at+1)
		return err
	}
	m.lanes[at].hear = m.now().Add(deafFor)
	return nil
}
