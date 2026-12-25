//go:build !linux

package marker

import "remarkablepro-common/application/logging"

// Open answers a plain pen off the tablet's Linux.
func Open(log logging.Logger) *Marker {
	log.Printf("the pen's device: %v", ErrNone)
	return &Marker{}
}
