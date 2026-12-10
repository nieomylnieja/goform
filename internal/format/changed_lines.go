package format

import (
	"slices"
	"strings"

	"github.com/nieomylnieja/goform/internal/gitdiff"
)

func selectLines(src []byte, ranges []gitdiff.Range) []bool {
	if ranges == nil {
		return nil
	}
	selected := make([]bool, len(src)+1)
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
func (s source) allows(edits []edit) bool {
	if s.selected == nil {
		return true
	}
	for _, e := range edits {
		start, end := s.file.Offset(e.start), s.file.Offset(e.end)
		if start == end {
			end++
		}
		if slices.Contains(s.selected[start:end], false) {
			return false
		}
		if e.start != e.end && end < len(s.text) && !s.selected[end] && end > 0 && s.text[end-1] == '\n' {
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

func (s source) selectionAfter(edits []edit, size int) []bool {
	if s.selected == nil {
		return nil
	}
	selected := make([]bool, 0, size+1)
	offset := 0
	// applyBetween has already sorted the edits. New bytes inherit the changed region.
	for _, e := range edits {
		selected = append(selected, s.selected[offset:s.file.Offset(e.start)]...)
		for range len(e.text) {
			selected = append(selected, true)
		}
		offset = s.file.Offset(e.end)
	}
	return append(selected, s.selected[offset:]...)
}
