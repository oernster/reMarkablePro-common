//go:build linux

package qtfb

import (
	"encoding/binary"
	"fmt"
	"image"
	"log"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// heard is a message the stand-in read, with when it did.
type heard struct {
	message []byte
	at      time.Time
}

// appLoad stands in for AppLoad: each connection has a reader of its own, which sleeps a second after a
// refresh mode, as the source of 0.6.0 does.
func appLoad(t *testing.T, size image.Point) (path string, said <-chan heard) {
	t.Helper()
	key := os.Getpid()
	shm := fmt.Sprintf(shmPathFormat, key)
	if err := os.WriteFile(shm, make([]byte, Bytes(size)), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(shm) })
	path = filepath.Join(t.TempDir(), "s")
	at, err := unix.Socket(unix.AF_UNIX, unix.SOCK_SEQPACKET, 0)
	if err == nil {
		err = unix.Bind(at, &unix.SockaddrUnix{Name: path})
	}
	if err == nil {
		err = unix.Listen(at, mostLanes)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { unix.Close(at) })
	all := make(chan heard, penQueue)
	serve := func(fd int) {
		defer unix.Close(fd)
		for {
			m := make([]byte, clientMessage)
			if n, _, err := unix.Recvfrom(fd, m, 0); err != nil || n == 0 {
				return
			}
			all <- heard{m, time.Now()}
			switch m[0] {
			case msgCustomInitialize:
				r := make([]byte, serverMessage)
				binary.LittleEndian.PutUint32(r[offShmKey:], uint32(key))
				binary.LittleEndian.PutUint64(r[offShmSize:], uint64(Bytes(size)))
				_ = unix.Send(fd, r, 0)
			case msgSetRefreshMode:
				time.Sleep(time.Second)
			}
		}
	}
	go func() {
		for {
			fd, _, err := unix.Accept(at)
			if err != nil {
				return
			}
			go serve(fd)
		}
	}()
	return path, all
}

// A frame is read at once after a refresh mode, on opening, as the pen is put down and as a page is
// left; the mode is read before it.
func TestAFrameDoesNotWaitForARefreshMode(t *testing.T) {
	const soon = 100 * time.Millisecond
	size := image.Pt(16, 8)
	path, said := appLoad(t, size)
	s, err := openAt(path, 1, size, log.New(t.Output(), "", 0))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	frame := image.NewRGBA(image.Rectangle{Max: size})
	for i, before := range []func() error{
		func() error { return nil }, func() error { return s.Quick(true) }, func() error { return s.Quick(false) },
	} {
		start := time.Now()
		if err := before(); err != nil {
			t.Fatal(err)
		}
		if err := s.Show(frame); err != nil {
			t.Fatal(err)
		}
		modes := 0
		for h := range said {
			if h.message[0] == msgSetRefreshMode {
				modes++
			}
			if h.message[0] != msgUpdate {
				continue
			}
			if took := h.at.Sub(start); took > soon || modes != 1 {
				t.Errorf("frame %d was read after %v and %d modes", i, took, modes)
			}
			break
		}
	}
}
