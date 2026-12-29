// Package version compares the versions of programs.
package version

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// ErrNotOne is words that are no version.
var ErrNotOne = errors.New("not a version")

// Compare tells whether version a is older than b (-1), the same (0) or later (1). A part that is
// missing counts as nought, so 1.2 is 1.2.0.
func Compare(a, b string) (int, error) {
	left, err := parts(a)
	if err != nil {
		return 0, err
	}
	right, err := parts(b)
	if err != nil {
		return 0, err
	}
	for len(left) < len(right) {
		left = append(left, 0)
	}
	for len(right) < len(left) {
		right = append(right, 0)
	}
	return slices.Compare(left, right), nil
}

// parts reads a version such as 1.3.0 into its numbers.
func parts(of string) ([]int, error) {
	var all []int
	for word := range strings.SplitSeq(strings.TrimSpace(of), ".") {
		n, err := strconv.Atoi(word)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("%w: %q", ErrNotOne, of)
		}
		all = append(all, n)
	}
	return all, nil
}
