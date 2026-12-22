//go:build linux

package qtfb

import (
	"fmt"
	"image"
	"sync"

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
	turns  chan struct{}
	closed chan struct{}
	once   sync.Once
}

// Open connects with the key AppLoad put in QTFB_KEY, asks for a surface of
// size and maps it. The surface keeps that size; each frame shown is the
// shape FrameSize gives for the turn AppLoad last reported.
func Open(key int32, size image.Point, log logging.Logger) (*Screen, error) {
	if !validSize(size) {
		return nil, fmt.Errorf("%w: %v", ErrFrameSize, size)
	}
	fd, err := unix.Socket(unix.AF_UNIX, unix.SOCK_SEQPACKET, 0)
	if err != nil {
		return nil, fmt.Errorf("qtfb socket: %w", err)
	}
	shm, err := handshake(fd, key, size)
	if err != nil {
		unix.Close(fd)
		return nil, err
	}
	if err := send(fd, encodeContentMode()); err != nil {
		unix.Munmap(shm)
		unix.Close(fd)
		return nil, fmt.Errorf("qtfb refresh mode: %w", err)
	}
	s := &Screen{fd: fd, shm: shm, log: log, turn: TurnNone, size: size,
		taps: make(chan image.Point, tapQueue), drags: make(chan surface.Drag, dragQueue), turns: make(chan struct{}, 1), closed: make(chan struct{})}
	go s.read()
	return s, nil
}

func handshake(fd int, key int32, size image.Point) ([]byte, error) {
	if err := unix.Connect(fd, &unix.SockaddrUnix{Name: SocketPath}); err != nil {
		return nil, fmt.Errorf("qtfb connect %s: %w", SocketPath, err)
	}
	if err := send(fd, encodeInit(key, size)); err != nil {
		return nil, fmt.Errorf("qtfb init: %w", err)
	}
	reply := make([]byte, serverMessage)
	n, _, err := unix.Recvfrom(fd, reply, 0)
	if err != nil {
		return nil, fmt.Errorf("qtfb init reply: %w", err)
	}
	shmKey, shmSize, err := decodeInitReply(reply[:n], size)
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
	_ = unix.Close(s.fd)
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
		if t, ok := decodeTouch(buf[:n]); ok {
			if stroke, ended := hands.take(t); ended {
				s.deliver(stroke)
			}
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
