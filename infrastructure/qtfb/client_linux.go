//go:build linux

package qtfb

import (
	"fmt"
	"image"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/surface"
)

// SocketPath is where AppLoad listens for qtfb clients.
const SocketPath = "/tmp/qtfb.sock"

const (
	shmPathFormat = "/dev/shm/qtfb_%d"
	tapQueue      = 8
	dragQueue     = 1
	// penQueue holds some ten seconds of the pen's movements, so a slow redraw
	// loses none.
	penQueue = 4096
	// heardWithin is left for AppLoad to take a mode in before the frame drawn for it is shown.
	heardWithin = 5 * time.Millisecond
)

// Screen is a connected qtfb window.
type Screen struct {
	fd     int
	shm    []byte
	log    logging.Logger
	mu     sync.Mutex
	turn   Turn
	size   image.Point
	taps   chan image.Point
	drags  chan surface.Drag
	least  int // how far a drag moves; none are told apart at 0
	pens   chan surface.Pen
	hands  chan int
	nib    func() surface.Nib
	writes bool // the pen writes rather than taps
	turns  chan struct{}
	closed chan struct{}
	once   sync.Once
	modes  modes
}

// Open connects with the key AppLoad put in QTFB_KEY, asks for a surface of
// size and maps it. The surface keeps that size; each frame shown is the
// shape FrameSize gives for the turn AppLoad last reported.
func Open(key int32, size image.Point, log logging.Logger) (*Screen, error) {
	return openAt(SocketPath, key, size, log)
}

// openAt is Open for AppLoad listening at path.
func openAt(path string, key int32, size image.Point, log logging.Logger) (*Screen, error) {
	if !validSize(size) {
		return nil, fmt.Errorf("%w: %v", ErrFrameSize, size)
	}
	fd, err := unix.Socket(unix.AF_UNIX, unix.SOCK_SEQPACKET, 0)
	if err != nil {
		return nil, fmt.Errorf("qtfb socket: %w", err)
	}
	shm, err := handshake(fd, path, key, size)
	if err != nil {
		unix.Close(fd)
		return nil, err
	}
	s := &Screen{fd: fd, shm: shm, log: log, turn: TurnNone, size: size,
		taps: make(chan image.Point, tapQueue), drags: make(chan surface.Drag, dragQueue), pens: make(chan surface.Pen, penQueue), hands: make(chan int, 1),
		nib: func() surface.Nib { return surface.Plain }, turns: make(chan struct{}, 1), closed: make(chan struct{}),
		modes: modes{open: func() (int, error) { return beside(path, key, size) }, send: send, shut: func(fd int) { _ = unix.Close(fd) }, now: time.Now}}
	if err := s.Quick(false); err != nil {
		unix.Munmap(shm)
		s.hangUp()
		return nil, fmt.Errorf("qtfb refresh mode: %w", err)
	}
	go s.read()
	return s, nil
}

// greet connects fd to AppLoad and asks for the surface of key.
func greet(fd int, path string, key int32, size image.Point) (shmKey int32, shmSize int, err error) {
	if err := unix.Connect(fd, &unix.SockaddrUnix{Name: path}); err != nil {
		return 0, 0, fmt.Errorf("qtfb connect %s: %w", path, err)
	}
	if err := send(fd, encodeInit(key, size)); err != nil {
		return 0, 0, fmt.Errorf("qtfb init: %w", err)
	}
	reply := make([]byte, serverMessage)
	n, _, err := unix.Recvfrom(fd, reply, 0)
	if err != nil {
		return 0, 0, fmt.Errorf("qtfb init reply: %w", err)
	}
	return decodeInitReply(reply[:n], size)
}

// beside is one more connection to the surface of key. What AppLoad says to it is left unread:
// AppLoad drops what no longer fits (read in its source).
func beside(path string, key int32, size image.Point) (int, error) {
	fd, err := unix.Socket(unix.AF_UNIX, unix.SOCK_SEQPACKET, 0)
	if err != nil {
		return 0, fmt.Errorf("qtfb socket: %w", err)
	}
	if _, _, err := greet(fd, path, key, size); err != nil {
		unix.Close(fd)
		return 0, err
	}
	return fd, nil
}

func handshake(fd int, socket string, key int32, size image.Point) ([]byte, error) {
	shmKey, shmSize, err := greet(fd, socket, key, size)
	if err != nil {
		return nil, err
	}
	path := fmt.Sprintf(shmPathFormat, shmKey)
	shmFd, err := unix.Open(path, unix.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("qtfb open %s: %w", path, err)
	}
	defer unix.Close(shmFd)
	shm, err := unix.Mmap(shmFd, 0, shmSize, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		return nil, fmt.Errorf("qtfb map %s: %w", path, err)
	}
	return shm, nil
}

func send(fd int, m []byte) error {
	for {
		if err := unix.Send(fd, m, 0); err != unix.EINTR {
			return err
		}
	}
}

// Show packs a frame into the surface against the current turn and asks for
// one update of the whole surface. A frame drawn before a turn arrived no
// longer fits and is refused; the turn's own signal makes the caller draw
// again.
func (s *Screen) Show(frame *image.RGBA) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := Pack(s.shm, frame, s.size, s.turn); err != nil {
		return err
	}
	return send(s.fd, encodeUpdateAll())
}

// ShowPart shows again the part of a frame that changed since it was shown.
func (s *Screen) ShowPart(frame *image.RGBA, part image.Rectangle) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	on, err := PackPart(s.shm, frame, part, s.size, s.turn)
	if err != nil || on.Empty() {
		return err
	}
	return send(s.fd, encodeUpdatePart(on))
}

// Quick asks for the refresh mode ink needs, else for the one colours do. It goes beside the
// frames, since AppLoad reads nothing more for a second from the connection that asks.
func (s *Screen) Quick(on bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := s.modes.ask(on)
	if err == nil {
		time.Sleep(heardWithin)
		return nil
	}
	s.log.Printf("qtfb: the refresh mode goes with the frames: %v", err)
	return send(s.fd, encodeMode(on))
}

// hangUp closes every connection to AppLoad, which then lets the surface go.
func (s *Screen) hangUp() {
	_ = unix.Close(s.fd)
	for _, l := range s.modes.lanes {
		s.modes.shut(l.fd)
	}
}

// Write makes the pen write: its movements go to Pens, each with what nib says
// of it, rather than tapping; two or three fingers tapping go to Hands. A hand
// resting beside the pen then taps nothing.
func (s *Screen) Write(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writes = on
	for range len(s.pens) {
		<-s.pens
	}
}

// Held says what tells of the pen beside AppLoad.
func (s *Screen) Held(nib func() surface.Nib) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nib = nib
}

// Pens delivers every movement of the pen while it writes.
func (s *Screen) Pens() <-chan surface.Pen { return s.pens }

// Hands delivers how many fingers tapped together while the pen writes, when
// there were more than one.
func (s *Screen) Hands() <-chan int { return s.hands }

// Layout is the layout frames must be drawn in now.
func (s *Screen) Layout() surface.Layout {
	s.mu.Lock()
	defer s.mu.Unlock()
	return LayoutOf(FrameSize(s.size, s.turn))
}

// Turns signals each time AppLoad reports a turn; Layout then says which
// layout to draw in. Signals do not queue up: one waiting stands for any
// number of turns since.
func (s *Screen) Turns() <-chan struct{} { return s.turns }

// Taps delivers touch and pen releases in frame coordinates.
func (s *Screen) Taps() <-chan image.Point { return s.taps }

// Drags delivers, in frame coordinates, each finger or pen that lifts at
// least that many pixels from where it touched. From the first call on such a
// lift is no longer a tap; an app that never calls it gets every lift as one.
func (s *Screen) Drags(least int) <-chan surface.Drag {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.least = least
	return s.drags
}

// Closed is closed when AppLoad closes the window or the socket fails.
func (s *Screen) Closed() <-chan struct{} { return s.closed }

// Close tells AppLoad the app is leaving and releases the surface.
func (s *Screen) Close() {
	s.once.Do(func() { close(s.closed) })
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = send(s.fd, encodeTerminate())
	_ = unix.Munmap(s.shm)
	s.hangUp()
}

// read waits for server messages until the window closes. A zero-length
// read is the server going away.
func (s *Screen) read() {
	defer func() {
		if p := recover(); p != nil {
			s.log.Printf("qtfb reader panicked: %v", p)
		}
		s.once.Do(func() { close(s.closed) })
	}()
	buf := make([]byte, serverMessage)
	var hands strokes
	var beside fingers
	for {
		n, _, err := unix.Recvfrom(s.fd, buf, 0)
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			s.log.Printf("qtfb read: %v", err)
			return
		}
		if n == 0 {
			s.log.Printf("qtfb window closed")
			return
		}
		if t, ok, err := decodeRotation(buf[:n]); ok {
			if err != nil {
				s.log.Printf("%v; keeping the current turn", err)
				continue
			}
			s.mu.Lock()
			s.turn = t
			s.mu.Unlock()
			s.log.Printf("qtfb: AppLoad reports rotation %d (0 none, 1 left, 2 right, 3 half turn)", t)
			select {
			case s.turns <- struct{}{}:
			default:
			}
			continue
		}
		if buf[0] != msgUserInput {
			s.log.Printf("qtfb: ignored message type %d", buf[0])
			continue
		}
		s.mu.Lock()
		writes := s.writes
		s.mu.Unlock()
		if phase, at, ok := decodePen(buf[:n]); ok && writes {
			beside.penned(time.Now())
			s.write(phase, at)
			continue
		}
		if t, ok := decodeTouch(buf[:n]); ok {
			if writes {
				s.tapped(beside.take(t, time.Now()))
				continue
			}
			if stroke, ended := hands.take(t); ended {
				s.deliver(stroke)
			}
		}
	}
}

// write hands over a movement of the pen. With the queue full a movement is
// dropped; a touch or a lift waits, since a stroke without its end never stops.
func (s *Screen) write(phase surface.Phase, at image.Point) {
	s.mu.Lock()
	p := surface.Pen{Phase: phase, At: ToFrame(at, s.size, s.turn), Nib: s.nib()}
	s.mu.Unlock()
	if phase == surface.Moved {
		select {
		case s.pens <- p:
		default:
		}
		return
	}
	select {
	case s.pens <- p:
	case <-s.closed:
	}
}

// tapped hands over fingers that tapped while the pen writes.
func (s *Screen) tapped(n int, at image.Point) {
	if n == 1 {
		s.deliver(surface.Drag{From: at, To: at})
	} else if n > 1 {
		select {
		case s.hands <- n:
		default:
		}
	}
}

// deliver hands over a stroke as a drag, else as a tap where it lifted. One
// arriving while the queue is full is dropped, as nobody is waiting for it.
func (s *Screen) deliver(stroke surface.Drag) {
	s.mu.Lock()
	d := surface.Drag{From: ToFrame(stroke.From, s.size, s.turn), To: ToFrame(stroke.To, s.size, s.turn)}
	dragged := s.least > 0 && d.AtLeast(s.least)
	s.mu.Unlock()
	if dragged {
		select {
		case s.drags <- d:
		default:
		}
		return
	}
	select {
	case s.taps <- d.To:
	default:
	}
}
