// Package logging declares the one port every layer above the domain may log
// through. The runtime package's log implements it.
package logging

// Logger writes one line to the log.
type Logger interface {
	Printf(format string, args ...any)
}
