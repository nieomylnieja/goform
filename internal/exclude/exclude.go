// Package exclude matches file paths against exclusion regular expressions.
package exclude

import (
	"os"
	"path/filepath"
	"regexp"
)

// Patterns excludes a file when any expression matches its path.
// The zero value excludes no files.
type Patterns []*regexp.Regexp

// Add compiles and appends an expression. It can be used with flag.Func.
func (p *Patterns) Add(expression string) error {
	pattern, err := regexp.Compile(expression)
	if err != nil {
		return err
	}
	*p = append(*p, pattern)
	return nil
}

// Match checks the cleaned path relative to the working directory.
// It does not resolve symlinks.
func (p Patterns) Match(path string) (bool, error) {
	if len(p) == 0 {
		return false, nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return false, err
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return false, err
	}
	path, err = filepath.Rel(dir, absolute)
	if err != nil {
		return false, err
	}
	for _, pattern := range p {
		if pattern.MatchString(path) {
			return true, nil
		}
	}
	return false, nil
}
