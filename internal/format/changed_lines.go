package format

import (
	"slices"
	"strings"

	"github.com/nieomylnieja/goform/internal/gitdiff"
)

type lineSelection []bool

func selectLines(src []byte, ranges []gitdiff.Range) lineSelection {
	if ranges == nil {
		return nil
	}
	selected := make(lineSelection, len(src)+1)
	line, next := 1, 0
	for offset := range selected {
		for next < len(ranges) && ranges[next].End < line {
			next++
		}
		selected[offset] = next < len(ranges) && ranges[next].Start <= line
		if offset < len(src) && src[offset] == '\n' {
			line++
		}
	}
	return selected
}

// Keep each rule's transformation atomic when some of its edits cross unchanged lines.
func (selected lineSelection) allows(s source, edits []edit) bool {
	if selected == nil {
		return true
	}
	for _, e := range edits {
		start, end := s.file.Offset(e.start), s.file.Offset(e.end)
		if start == end {
			end++
		}
		if slices.Contains(selected[start:end], false) {
			return false
		}
		if e.start != e.end && end < len(s.text) && !selected[end] && end > 0 && s.text[end-1] == '\n' {
			// An unchanged line must still begin on its own line after the replacement.
			if e.text != "" && !strings.HasSuffix(e.text, "\n") {
				return false
			}
			if e.text == "" && start > 0 && s.text[start-1] != '\n' {
				return false
			}
		}
	}
	return true
}

func (selected lineSelection) after(s source, edits []edit, size int) lineSelection {
	if selected == nil {
		return nil
	}
	next := make(lineSelection, 0, size+1)
	offset := 0
	// applyBetween has already sorted the edits. New bytes inherit the changed region.
	for _, e := range edits {
		next = append(next, selected[offset:s.file.Offset(e.start)]...)
		for range len(e.text) {
			next = append(next, true)
		}
		offset = s.file.Offset(e.end)
	}
	return append(next, selected[offset:]...)
}
