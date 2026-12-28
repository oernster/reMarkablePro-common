//go:build linux

package marker

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/unix"

	"remarkablepro-common/application/logging"
)

const (
	// names are where the kernel says what each input device is called; the
	// Paper Pro's pen is "Elan marker input".
	names    = "/sys/class/input/event*/device/name"
	called   = "marker"
	devices  = "/dev/input"
	atOnce   = 64 // events read together
	axisInfo = 6  // the numbers the kernel tells of an axis; the first is where it is, the third its largest
	largest  = 2
	intSize  = 4

	// The kernel's request for an axis (EVIOCGABS).
	readRequest = 2 << 30
	sizeShift   = 16
	inputGroup  = 'E' << 8
	axisBase    = 0x40
)

// Open reads the pen until the app ends. What stops it is logged; the pen is
// then a plain one.
func Open(log logging.Logger) *Marker {
	m := &Marker{}
	f, err := find()
	if err != nil {
		log.Printf("the pen's device: %v; every line is drawn at one pressure", err)
		return m
	}
	var axes [4]axis
	for i, code := range []int{absPressure, absTiltX, absX, absY} {
		var wrong error
		axes[i], wrong = asked(f, code)
		err = errors.Join(err, wrong)
	}
	if err != nil {
		log.Printf("the pen's device: %v; every line is drawn at one pressure", err)
		f.Close()
		return m
	}
	m.ready(axes[0].most, axes[1].most, axes[2], axes[3])
	go func() {
		defer func() {
			if p := recover(); p != nil {
				log.Printf("the pen's reader panicked: %v", p)
			}
			m.lost()
			f.Close()
		}()
		buf := make([]byte, atOnce*eventSize)
		for {
			n, err := f.Read(buf)
			if err != nil {
				log.Printf("the pen's device: %v; every line is drawn at one pressure", err)
				return
			}
			m.take(buf[:n])
		}
	}()
	return m
}

func find() (*os.File, error) {
	paths, err := filepath.Glob(names)
	if err != nil {
		return nil, err
	}
	for _, p := range paths {
		name, err := os.ReadFile(p)
		if err == nil && strings.Contains(strings.ToLower(string(name)), called) {
			return os.Open(filepath.Join(devices, filepath.Base(filepath.Dir(filepath.Dir(p)))))
		}
	}
	return nil, ErrNone
}

// asked is an axis as the device gives it now.
func asked(f *os.File, code int) (axis, error) {
	var info [axisInfo]int32
	request := uintptr(readRequest | axisInfo*intSize<<sizeShift | inputGroup | (axisBase + code))
	if _, _, e := unix.Syscall(unix.SYS_IOCTL, f.Fd(), request, uintptr(unsafe.Pointer(&info))); e != 0 {
		return axis{}, fmt.Errorf("axis %#x: %w", code, e)
	}
	return axis{at: info[0], most: info[largest]}, nil
}
