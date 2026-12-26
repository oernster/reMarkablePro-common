// Package table writes a journal's copy, a CSV file whole or not at all; it
// reads one back too.
package table

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"os"

	"remarkablepro-common/infrastructure/atomic"
)

// File is where a copy is written, one taking the place of the last.
type File string

// Copy writes rows and answers where they are.
func (f File) Copy(rows [][]string) (string, error) {
	var out bytes.Buffer
	if err := csv.NewWriter(&out).WriteAll(rows); err != nil {
		return "", err
	}
	return string(f), atomic.Write(string(f), out.Bytes())
}

// Read answers the rows of a copy. A file that is no table, its rows not all as
// long as its first among them, gives none; so does one that is not there.
func (f File) Read() ([][]string, error) {
	raw, err := os.ReadFile(string(f))
	if err != nil {
		return nil, err
	}
	rows, err := csv.NewReader(bytes.NewReader(raw)).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", f, err)
	}
	return rows, nil
}
