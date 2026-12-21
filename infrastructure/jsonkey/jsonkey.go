// Package jsonkey rewrites top-level keys of a JSON settings file, keeping
// every other key as written, so an app saving what the owner chose on the
// tablet never loses what the owner wrote by hand.
package jsonkey

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"remarkablepro-common/infrastructure/atomic"
)

// Set sets key in the JSON object at path to value, as SetAll does.
func Set(path, key string, value any) error {
	return SetAll(path, map[string]any{key: value})
}

// SetAll sets every key in values in the JSON object at path, written
// atomically in one step, so either every key is written or none is. A
// file that is not there is taken as an empty object and made, folder and
// all; a file that cannot be read or is not a JSON object is an error naming
// it; the file is left as it was.
func SetAll(path string, values map[string]any) error {
	fields := map[string]json.RawMessage{}
	raw, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("settings file %s: %w", path, err)
	default:
		if err := json.Unmarshal(raw, &fields); err != nil {
			return fmt.Errorf("settings file %s is not a JSON object: %w", path, err)
		}
	}
	for key, value := range values {
		encoded, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("settings file %s: %s: %w", path, key, err)
		}
		fields[key] = encoded
	}
	out, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return fmt.Errorf("settings file %s: %w", path, err)
	}
	if err := atomic.Write(path, append(out, '\n')); err != nil {
		return fmt.Errorf("settings file %s: %w", path, err)
	}
	return nil
}
