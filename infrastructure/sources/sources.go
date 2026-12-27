// Package sources holds what is built into an atlas to the sources it names and makes its
// photographs. Only the commands that make an app's data use it, never an app.
package sources

import "errors"

// ErrSource is something built in that its source does not have.
var ErrSource = errors.New("not as its source has it")
