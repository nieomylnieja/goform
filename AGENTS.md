# Agent guide

Before changing rule behavior, read [README.md](README.md#rules).
Update its rule table when adding a rule or changing its contract.

## Formatting rules

- Give each rule one camelCase name. Use it for the unexported type,
  `internal/format/<name>.go`, its Markdown fixture, and its README entry.
  Give the type an `edits(source) []editGroup` method.
  Register it in the rule list in [format.go](internal/format/format.go).
- Return atomic groups of nonoverlapping edits against the current source positions.
  Order groups by their start position and cover the syntax whose layout informed
  their edits with each group's range.
  Include nested candidates even when they overlap an enclosing group.
  Return no groups when the source already satisfies the rule.
  `Format` filters groups by the line selection and batches groups on separate
  source lines. It reparses after each batch, then repeats.
  Keep selection policy in the formatting engine.
  Keep rules convergent and check interactions with existing rules.
- Reuse [source.go](internal/format/source.go) and
  [list.go](internal/format/list.go) for source ranges, indentation, and lists.
  Preserve comments, directives, raw string contents, and newline style.
  Use type information when syntax alone cannot distinguish constructs.

## Lint rules

- Give each rule one camelCase name. Use it for the analyzer variable,
  its `Name` field, `internal/lint/<name>.go`, and its README entry.
  Use `*analysis.Analyzer` for the variable type.
  Register it with `multichecker.Main` in
  [command.go](internal/lint/command.go).
- Use `pass.TypesInfo` to identify symbols and types rather than matching
  identifier spelling. Report findings through `pass.Report`.
  Use [assertCheck.go](internal/lint/assertCheck.go) as the existing example.

## Tests

- Test formatting through `Format` with the fixture helper in
  [format_test.go](internal/format/format_test.go).
  Add cases to the owning Markdown fixture in `internal/format/testdata/`.
  For a new rule, add a fixture and a test that calls `testFormatFixture`.
- Each fixture case has a `##` heading, then `### Input` and `### Want`
  sections with fenced `go` blocks. Omit the package declaration because the
  helper adds `package p`. Preserve exact whitespace in expected output.
  The helper checks output equality and idempotence through the full pipeline.
- Cover inputs that trigger the rule and similar inputs that must remain
  unchanged. Include relevant boundaries, comments, nesting, and rule interactions.
- Test analyzers with `analysistest.Run`, as in
  [linter_test.go](internal/lint/linter_test.go).
  Put fixtures under `internal/lint/testdata/src/` and mark expected diagnostics
  with `// want "regexp"`. Include cases without diagnostics.
  Extend the local Testify stubs when a fixture needs another API signature.

## CLI tests

- Extend [main.bats](tests/cli/main.bats) for general command behavior:
  arguments, stdin, stdout/stderr, exit status, and file effects.
  Keep individual rule cases and diagnostic wording in the Go suites above.
- Reuse `run_cli`, which runs the built binary and captures stdout and stderr
  separately. Check `status` before `output` (stdout), `stderr`, and file contents.
  Preserve captured trailing newlines in stdout assertions.
- Each test runs in `BATS_TEST_TMPDIR`. Copy mutable fixtures from `TESTDATA`
  before running commands that write files. Keep shared expected output in
  `tests/cli/testdata/` and reuse `prepare_directory` or `prepare_lint_module`
  for directory and package-loading cases.

## Verification

Use [justfile](justfile) for formatting, test, and check recipes.
[devbox.json](devbox.json) defines the development tools.
The combined test target runs both Go and Bats suites.
The CLI target builds the binary before running Bats.
Run the affected Go package tests first, then both suites for rule changes.
Check Markdown fixtures as documentation as well as executable test data.
