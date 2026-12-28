package packing

import (
	"encoding/json"
	"fmt"
	"io/fs"
)

// List reads a list built into an app as JSON into what into points at. A failure is wrong, which
// says whose data it is, with the file and why.
func List(in fs.FS, name string, into any, wrong error) error {
	raw, err := fs.ReadFile(in, name)
	if err != nil {
		return fmt.Errorf("%w: %v", wrong, err)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("%w: %s: %v", wrong, name, err)
	}
	return nil
}
