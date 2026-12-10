// Package lint runs Go analysis checks.
package lint

import (
	"flag"
	"os"

	"golang.org/x/tools/go/analysis/multichecker"
)

// RunCommand runs the lint subcommand and exits with the analysis driver's status.
func RunCommand(args []string) {
	if len(args) == 0 {
		args = []string{"."}
	}
	// The Go analysis driver reads process arguments and flags directly.
	os.Args = append([]string{"goform lint"}, args...)
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	multichecker.Main(
		assertCheckAnalyzer,
		fixtureDataAnalyzer,
		namedReturnsAnalyzer,
		receiverNamesAnalyzer,
		structReturnAnalyzer,
		valueReceiverAnalyzer,
	)
}
