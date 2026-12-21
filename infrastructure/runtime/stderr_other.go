//go:build !linux

package runtime

// KeepStderr does nothing off Linux, where the dashboard never runs; it
// exists so the package builds everywhere.
func (l *Log) KeepStderr() error { return nil }
