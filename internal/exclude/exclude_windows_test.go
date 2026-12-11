package exclude_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nieomylnieja/goform/internal/exclude"
)

func TestMatchOtherVolume(t *testing.T) {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	volume := "C:"
	if strings.EqualFold(filepath.VolumeName(dir), volume) {
		volume = "D:"
	}
	path := volume + `\src\main.go`

	for _, test := range []struct {
		pattern string
		want    bool
	}{
		{pattern: `\.go$`, want: true},
		{pattern: "^" + volume + `/src/main\.go$`, want: true},
		{pattern: `_test\.go$`, want: false},
	} {
		t.Run(test.pattern, func(t *testing.T) {
			var patterns exclude.Patterns
			if err := patterns.Add(test.pattern); err != nil {
				t.Fatal(err)
			}
			got, err := patterns.Match(path)
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Errorf("Match(%q) = %v, want %v", path, got, test.want)
			}
		})
	}
}
