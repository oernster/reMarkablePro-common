// Package runtime provides the system clock and the size-capped log file.
package runtime

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

// SystemClock implements the application's Clock; it is the only reader of
// the wall clock in the program.
type SystemClock struct{}

// Now returns the current instant by the clock alone (Round): the reading Go
// keeps beside it stands still while the tablet sleeps, so an age worked out
// from that would leave the sleep out.
func (SystemClock) Now() time.Time { return time.Now().Round(0) }

// MaxLogBytes caps the log: at start a larger log is moved aside to ".1",
// replacing any older one, so at most two capped files exist.
const MaxLogBytes = 512 << 10

const (
	dirMode  = 0o755
	fileMode = 0o644
)

// Log implements the application's Logger.
type Log struct {
	logger *log.Logger
	file   *os.File
}

// OpenLog opens the log at path. It echoes nowhere: KeepStderr points
// standard error at the same file, so an echo would write every line twice.
func OpenLog(path string) (*Log, error) {
	if err := os.MkdirAll(filepath.Dir(path), dirMode); err != nil {
		return nil, err
	}
	if info, err := os.Stat(path); err == nil && info.Size() > MaxLogBytes {
		if err := os.Rename(path, path+".1"); err != nil {
			return nil, fmt.Errorf("rotating log: %w", err)
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, fileMode)
	if err != nil {
		return nil, err
	}
	return &Log{logger: log.New(f, "", log.LstdFlags|log.LUTC), file: f}, nil
}

// Printf writes one line.
func (l *Log) Printf(format string, args ...any) { l.logger.Printf(format, args...) }

// Close closes the file.
func (l *Log) Close() error { return l.file.Close() }
