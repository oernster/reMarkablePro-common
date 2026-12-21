//go:build linux

package runtime

import "golang.org/x/sys/unix"

// stderrFd is standard error's descriptor on Linux.
const stderrFd = 2

// KeepStderr points the process's standard error at the log file, so even
// the Go runtime's own crash report lands somewhere it can be read.
func (l *Log) KeepStderr() error {
	return unix.Dup3(int(l.file.Fd()), stderrFd, 0)
}
