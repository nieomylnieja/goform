// Package lint runs Go analysis checks.
package lint

import (
	"flag"
	"os"
	"strings"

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
		filterDiagnostics(assertCheckAnalyzer, &changed),
		filterDiagnostics(fixtureDataAnalyzer, &changed),
		filterDiagnostics(namedReturnsAnalyzer, &changed),
		filterDiagnostics(receiverNamesAnalyzer, &changed),
		filterDiagnostics(structReturnAnalyzer, &changed),
		filterDiagnostics(valueReceiverAnalyzer, &changed),
	)
}

func filterDiagnostics(analyzer *analysis.Analyzer, changed *gitdiff.Lines) *analysis.Analyzer {
	filtered := *analyzer
	filtered.Run = func(pass *analysis.Pass) (any, error) {
		if *changed == nil {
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
			if changed.Contains(pos.Filename, pos.Line) {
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
	since := false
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
		since = since || name == "since"
		// These value-taking flags belong to the pinned x/tools analysis driver.
		switch name {
		case "since", "c", "cpuprofile", "debug", "memprofile", "tags", "trace":
			if !hasValue {
				if i+1 == len(args) {
					return args
				}
				i++
			}
		}
	}
	if len(args) == 0 || since {
		return append(args, ".")
	}
	return args
}
