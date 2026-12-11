// Package lint runs Go analysis checks.
package lint

import (
	"flag"
	"os"
	"strings"

	"github.com/nieomylnieja/goform/internal/exclude"
	"github.com/nieomylnieja/goform/internal/gitdiff"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/multichecker"
)

// RunCommand runs the lint subcommand and exits with the analysis driver's status.
func RunCommand(args []string) {
	args = defaultPackage(args)
	// The Go analysis driver reads process arguments and flags directly.
	os.Args = append([]string{"goform lint"}, args...)
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	var excluded exclude.Patterns
	flag.Func("exclude", "exclude findings in files matching path `regexp` (repeatable)", excluded.Add)
	var changed gitdiff.Lines
	flag.Func(
		"since",
		"report only findings on lines changed since the merge base of HEAD and Git ref",
		func(ref string) error {
			var err error
			changed, err = gitdiff.Since(ref)
			return err
		},
	)
	multichecker.Main(
		filterDiagnostics(assertCheck, &changed, &excluded),
		filterDiagnostics(fixtureData, &changed, &excluded),
		filterDiagnostics(namedReturns, &changed, &excluded),
		filterDiagnostics(receiverNames, &changed, &excluded),
		filterDiagnostics(structReturn, &changed, &excluded),
		filterDiagnostics(valueReceiver, &changed, &excluded),
	)
}

func filterDiagnostics(
	analyzer *analysis.Analyzer,
	changed *gitdiff.Lines,
	excluded *exclude.Patterns,
) *analysis.Analyzer {
	filtered := *analyzer
	filtered.Run = func(pass *analysis.Pass) (any, error) {
		if *changed == nil && len(*excluded) == 0 {
			return analyzer.Run(pass)
		}
		filteredPass := *pass
		positions := diagnosticPositions(pass)
		var positionErr error
		filteredPass.Report = func(diagnostic analysis.Diagnostic) {
			pos, err := positions(diagnostic.Pos)
			if err != nil {
				positionErr = err
				return
			}
			skip, err := excluded.Match(pos.Filename)
			if err != nil {
				positionErr = err
				return
			}
			if !skip && (*changed == nil || changed.Contains(pos.Filename, pos.Line)) {
				pass.Report(diagnostic)
			}
		}
		result, err := analyzer.Run(&filteredPass)
		if err != nil {
			return result, err
		}
		return result, positionErr
	}
	return &filtered
}

func defaultPackage(args []string) []string {
	defaultCurrent := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			if i+1 < len(args) {
				return args
			}
			break
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			return args
		}
		name, _, hasValue := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		defaultCurrent = defaultCurrent || name == "since" || name == "exclude"
		// These value-taking flags belong to the pinned x/tools analysis driver.
		switch name {
		case "exclude", "since", "c", "cpuprofile", "debug", "memprofile", "tags", "trace":
			if !hasValue {
				if i+1 == len(args) {
					return args
				}
				i++
			}
		}
	}
	if len(args) == 0 || defaultCurrent {
		return append(args, ".")
	}
	return args
}
