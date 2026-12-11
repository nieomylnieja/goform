#!/usr/bin/env bats
# Bats runs tests after it loads the file-local helpers.
# shellcheck disable=SC2218
# cspell:ignore gpgsign

setup_file() {
    export GOFORM_BIN="${BATS_TEST_DIRNAME}/../../bin/goform"
    export TESTDATA="${BATS_TEST_DIRNAME}/testdata"
    export LC_ALL=C TERM=dumb COLUMNS=80 NO_COLOR=1
    export GOENV=off GOWORK=off GOPROXY=off GOTOOLCHAIN=local GO111MODULE=on GOFLAGS=
}

setup() {
    cd "${BATS_TEST_TMPDIR}" || return 1
}

@test "help flags print usage to stdout" {
    local flag
    for flag in -h --help; do
        run_cli "${flag}"

        [ "${status}" -eq 0 ]
        [ "${output}" = "$(<"${TESTDATA}/usage.txt")"$'\n' ]
        [ "${stderr}" = "" ]
    done
}

@test "no command reports usage on stderr with status 2" {
    run_cli

    [ "${status}" -eq 2 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "$(<"${TESTDATA}/usage.txt")" ]
}

@test "unknown command reports the command and usage with status 2" {
    run_cli unknown

    [ "${status}" -eq 2 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "goform: unknown command \"unknown\"
$(<"${TESTDATA}/usage.txt")" ]
}

@test "fmt help flags print subcommand usage" {
    local flag
    for flag in -h --help; do
        run_cli fmt "${flag}"

        [ "${status}" -eq 0 ]
        [ "${output}" = "" ]
        [ "${stderr}" = "$(<"${TESTDATA}/fmt-help.txt")" ]
    done
}

@test "fmt rejects unknown flags with status 2" {
    run_cli fmt -unknown

    [ "${status}" -eq 2 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "flag provided but not defined: -unknown
$(<"${TESTDATA}/fmt-help.txt")" ]
}

@test "fmt rejects multiple paths with status 2" {
    run_cli fmt first.go second.go

    [ "${status}" -eq 2 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "$(<"${TESTDATA}/fmt-help.txt")" ]
}

@test "fmt reads stdin with an omitted path or a dash" {
    local mode
    for mode in omitted dash; do
        if [ "${mode}" = omitted ]; then
            run_cli fmt <"${TESTDATA}/source.go.txt"
        else
            run_cli fmt - <"${TESTDATA}/source.go.txt"
        fi

        [ "${status}" -eq 0 ]
        [ "${output}" = "$(<"${TESTDATA}/formatted.go.txt")"$'\n' ]
        [ "${stderr}" = "" ]
    done
}

@test "fmt prints a file without changing it" {
    cp -- "${TESTDATA}/source.go.txt" 'source file.go'

    run_cli fmt 'source file.go'

    [ "${status}" -eq 0 ]
    [ "${output}" = "$(<"${TESTDATA}/formatted.go.txt")"$'\n' ]
    [ "${stderr}" = "" ]
    cmp -- "${TESTDATA}/source.go.txt" 'source file.go'
}

@test "fmt -w writes the file and preserves its hard links" {
    cp -- "${TESTDATA}/source.go.txt" 'source file.go'
    ln -- 'source file.go' linked.go

    run_cli fmt -w linked.go

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]
    cmp -- "${TESTDATA}/formatted.go.txt" 'source file.go'
    cmp -- "${TESTDATA}/formatted.go.txt" linked.go
}

@test "fmt -w rejects stdin with status 2" {
    run_cli fmt -w <"${TESTDATA}/source.go.txt"

    [ "${status}" -eq 2 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "goform fmt: -w requires a path" ]

    run_cli fmt -w - <"${TESTDATA}/source.go.txt"

    [ "${status}" -eq 2 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "goform fmt: -w requires a path" ]
}

@test "fmt -w leaves invalid source unchanged and reports status 1" {
    printf 'not Go source\n' >invalid.go
    cp -- invalid.go original.txt

    run_cli fmt -w invalid.go

    [ "${status}" -eq 1 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "invalid.go: 1:1: expected 'package', found not" ]
    cmp -- original.txt invalid.go
}

@test "fmt reports missing input on stderr with status 1" {
    run_cli fmt missing.go

    [ "${status}" -eq 1 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "lstat missing.go: no such file or directory" ]
}

@test "fmt recursively prints Go files and skips hidden and unrelated files" {
    prepare_directory

    run_cli fmt .

    [ "${status}" -eq 0 ]
    [ "${output}" = "$(cat "${TESTDATA}/formatted.go.txt" nested-formatted.txt)"$'\n' ]
    [ "${stderr}" = "" ]
    assert_directory_files source.go.txt
}

@test "fmt -w recursively writes Go files and skips hidden and unrelated files" {
    prepare_directory

    run_cli fmt -w .

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]
    assert_directory_files formatted.go.txt
}

@test "fmt reads symlinks to Go files in a directory" {
    cp -- "${TESTDATA}/source.go.txt" source.txt
    mkdir sources
    ln -s -- ../source.txt sources/link.go

    run_cli fmt sources

    [ "${status}" -eq 0 ]
    [ "${output}" = "$(<"${TESTDATA}/formatted.go.txt")"$'\n' ]
    [ "${stderr}" = "" ]
    cmp -- "${TESTDATA}/source.go.txt" source.txt
}

@test "fmt -exclude skips matching files for stdout and writes" {
    prepare_directory

    run_cli fmt -exclude '^nested/' .

    [ "${status}" -eq 0 ]
    [ "${output}" = "$(<"${TESTDATA}/formatted.go.txt")"$'\n' ]
    [ "${stderr}" = "" ]
    assert_directory_files source.go.txt

    run_cli fmt -exclude '^nested/' -w .

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]
    cmp -- "${TESTDATA}/formatted.go.txt" example.go
    cmp -- nested-original.txt nested/example.go
}

@test "fmt -exclude accepts repeated patterns and succeeds when all files match" {
    prepare_directory
    printf 'not Go source\n' >nested/broken.go

    run_cli fmt -exclude '^example\.go$' --exclude='^nested/' -w .

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]
    assert_directory_files source.go.txt
    [ "$(<nested/broken.go)" = 'not Go source' ]
}

@test "fmt -exclude normalizes explicit relative and absolute paths" {
    mkdir -p project/nested
    printf 'not Go source\n' >project/nested/example.go
    cd project

    local path
    for path in ./nested/../nested/example.go ../project/nested/example.go "${BATS_TEST_TMPDIR}/project/nested/example.go"; do
        run_cli fmt -exclude '^nested/example\.go$' -w "${path}"

        [ "${status}" -eq 0 ]
        [ "${output}" = "" ]
        [ "${stderr}" = "" ]
        [ "$(<nested/example.go)" = 'not Go source' ]
    done
}

@test "fmt -exclude matches symlink names without resolving their targets" {
    cp -- "${TESTDATA}/source.go.txt" source.txt
    mkdir sources
    ln -s -- ../source.txt sources/link.go

    run_cli fmt -exclude '^sources/link\.go$' -w sources

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]
    cmp -- "${TESTDATA}/source.go.txt" source.txt

    run_cli fmt -exclude '^source\.txt$' sources

    [ "${status}" -eq 0 ]
    [ "${output}" = "$(<"${TESTDATA}/formatted.go.txt")"$'\n' ]
    [ "${stderr}" = "" ]
}

@test "fmt -exclude ignores patterns when reading stdin" {
    local mode
    for mode in omitted dash; do
        if [ "${mode}" = omitted ]; then
            run_cli fmt -exclude '.*' <"${TESTDATA}/source.go.txt"
        else
            run_cli fmt -exclude '.*' - <"${TESTDATA}/source.go.txt"
        fi

        [ "${status}" -eq 0 ]
        [ "${output}" = "$(<"${TESTDATA}/formatted.go.txt")"$'\n' ]
        [ "${stderr}" = "" ]
    done
}

@test "exclude rejects invalid regular expressions before processing files" {
    cp -- "${TESTDATA}/source.go.txt" example.go

    local command
    for command in fmt lint; do
        run_cli "${command}" -exclude '['

        [ "${status}" -eq 2 ]
        [ "${output}" = "" ]
        [ "${stderr%%$'\n'*}" = "invalid value \"[\" for flag -exclude: error parsing regexp: missing closing ]: \`[\`" ]
        cmp -- "${TESTDATA}/source.go.txt" example.go
    done
}

@test "exclude requires a value" {
    local command
    for command in fmt lint; do
        run_cli "${command}" -exclude

        [ "${status}" -eq 2 ]
        [ "${output}" = "" ]
        [ "${stderr%%$'\n'*}" = 'flag needs an argument: -exclude' ]
    done
}

@test "lint checks the current package when no pattern is given" {
    prepare_lint_module

    run_cli lint

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]
}

@test "lint accepts an explicit package pattern" {
    prepare_lint_module

    run_cli lint .

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]
}

@test "lint accepts camelCase rule names" {
    prepare_lint_module

    local name
    for name in assertCheck fixtureData namedReturns receiverNames structReturn valueReceiver; do
        run_cli lint "-${name}" .

        [ "${status}" -eq 0 ]
        [ "${output}" = "" ]
        [ "${stderr}" = "" ]
    done
}

@test "lint findings use stderr and status 3" {
    prepare_lint_module
    printf 'package example\n\nfunc results() (int, int, int) { return 0, 0, 0 }\n' >example.go

    run_cli lint

    [ "${status}" -eq 3 ]
    [ "${output}" = "" ]
    # Rule wording has unit coverage; this checks the CLI's diagnostic location.
    [[ "${stderr}" == "${BATS_TEST_TMPDIR}/example.go:"* ]]
}

@test "lint recursive patterns include child package tests and report load failures" {
    prepare_lint_module

    run_cli lint ./...

    [ "${status}" -eq 1 ]
    [ "${output}" = "" ]
    # The Go package loader supplies toolchain-specific syntax diagnostics.
    [[ "${stderr}" == *'/nested/broken_test.go:'* ]]
}

@test "lint -exclude defaults to the current package and preserves analysis flags" {
    prepare_lint_module
    printf 'package example\n\nfunc results() (int, int, int) { return 0, 0, 0 }\n' >example.go

    run_cli lint -exclude '^example\.go$' -namedReturns

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]

    run_cli lint --exclude='^example\.go$' -c 1 -json --

    [ "${status}" -eq 0 ]
    [ "${output}" = $'{}\n' ]
    [ "${stderr}" = "" ]
}

@test "lint -exclude filters findings in source and test files with repeated patterns" {
    prepare_lint_module
    printf 'package example\n\nfunc results() (int, int, int) { return 0, 0, 0 }\n' >example.go
    printf 'package nested\n\nfunc results() (int, int, int) { return 0, 0, 0 }\n' >nested/broken_test.go

    run_cli lint -exclude '^example\.go$' ./...

    [ "${status}" -eq 3 ]
    [ "${output}" = "" ]
    [[ "${stderr}" == "${BATS_TEST_TMPDIR}/nested/broken_test.go:"* ]]
    [[ "${stderr}" != *$'\n'* ]]

    run_cli lint -exclude '^example\.go$' -exclude='_test\.go$' ./...

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]
}

@test "lint -exclude uses physical paths from the current subdirectory" {
    prepare_lint_module
    printf 'package nested\n\n//line virtual.go:500\nfunc results() (int, int, int) { return 0, 0, 0 }\n' >nested/broken_test.go
    cd nested

    run_cli lint -exclude '^virtual\.go$' .

    [ "${status}" -eq 3 ]
    [ "${output}" = "" ]
    [[ "${stderr}" == *'/virtual.go:500:'* ]]

    run_cli lint -exclude '^broken_test\.go$'

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]
}

@test "lint -exclude preserves package load errors in matching files" {
    prepare_lint_module

    run_cli lint -exclude '.*' ./...

    [ "${status}" -eq 1 ]
    [ "${output}" = "" ]
    [[ "${stderr}" == *'/nested/broken_test.go:'* ]]
}

@test "exclude combines with since for formatting and lint findings" {
    prepare_lint_module
    prepare_git_repository
    cp -- "${TESTDATA}/source.go.txt" example.go
    printf 'package example\n\nfunc results() (int, int, int) { return 0, 0, 0 }\n' >example_test.go

    run_cli fmt -since HEAD -exclude '^example\.go$' -w .

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]
    cmp -- "${TESTDATA}/source.go.txt" example.go

    run_cli lint -exclude '_test\.go$' -since HEAD

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]

    run_cli lint -since HEAD -exclude '^example\.go$'

    [ "${status}" -eq 3 ]
    [ "${output}" = "" ]
    [[ "${stderr}" == "${BATS_TEST_TMPDIR}/example_test.go:3:"* ]]
}

@test "lint enables structReturn by default and supports selecting or disabling it" {
    prepare_lint_module
    printf 'package example\n\ntype result struct { A, B, C int }\nfunc newResult() result { return result{} }\n' >example.go

    run_cli lint

    [ "${status}" -eq 3 ]
    [ "${output}" = "" ]
    [[ "${stderr}" == "${BATS_TEST_TMPDIR}/example.go:"* ]]

    run_cli lint -structReturn .

    [ "${status}" -eq 3 ]
    [ "${output}" = "" ]
    [[ "${stderr}" == "${BATS_TEST_TMPDIR}/example.go:"* ]]

    run_cli lint -structReturn=false .

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]

    prepare_git_repository

    run_cli lint -since HEAD -structReturn .

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]

    sed 's/newResult/changedResult/' example.go >changed.txt
    cp -- changed.txt example.go

    run_cli lint -since HEAD -structReturn .

    [ "${status}" -eq 3 ]
    [ "${output}" = "" ]
    [[ "${stderr}" == "${BATS_TEST_TMPDIR}/example.go:4:"* ]]
}

@test "fmt -since selects changed lines from the merge base and preserves unchanged lines" {
    # Give main and feature a shared ancestor.
    cp -- "${TESTDATA}/since-base.go.txt" example.go
    prepare_git_repository
    git branch feature

    # Advance main so comparing against its tip would produce a different diff.
    cp -- "${TESTDATA}/since-formatted.go.txt" example.go
    git add example.go
    git commit -qm 'advance target'

    # Change feature independently of main.
    git checkout -q feature
    cp -- "${TESTDATA}/since-source.go.txt" example.go
    git add example.go
    git commit -qm 'change branch'

    # Broad Git context must not select unchanged lines.
    git config diff.interHunkContext 100

    GIT_DIFF_OPTS=-U100 run_cli fmt -since main example.go

    [ "${status}" -eq 0 ]
    [ "${output}" = "$(<"${TESTDATA}/since-formatted.go.txt")"$'\n' ]
    [ "${stderr}" = "" ]
    cmp -- "${TESTDATA}/since-source.go.txt" example.go

    run_cli fmt -since main -w .

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]
    cmp -- "${TESTDATA}/since-formatted.go.txt" example.go

    run_cli fmt -since main -w .

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]
    cmp -- "${TESTDATA}/since-formatted.go.txt" example.go
}

@test "fmt -since handles renamed, staged, unstaged, and untracked files from a subdirectory" {
    # Include invalid baseline source that must remain untouched.
    mkdir sources
    cp -- "${TESTDATA}/since-base.go.txt" sources/old.go
    cp -- "${TESTDATA}/source.go.txt" sources/pure.go
    cp -- "${TESTDATA}/since-base.go.txt" sources/unstaged.go
    printf 'package example\n\nvar deleted = 1\n' >sources/deleted.go
    printf 'not Go source\n' >sources/untouched.go
    prepare_git_repository

    # Stage an edited rename with whitespace and quotes in its path.
    local renamed=$'renamed "file"\t\n.go'
    git mv sources/old.go "sources/${renamed}"
    cp -- "${TESTDATA}/since-source.go.txt" "sources/${renamed}"
    git add -- "sources/${renamed}"

    # Leave another edit unstaged, a rename unchanged, and a tracked file deleted.
    cp -- "${TESTDATA}/since-source.go.txt" sources/unstaged.go
    git mv sources/pure.go 'sources/pure rename.go'
    git rm -q sources/deleted.go

    # New staged and untracked files count as entirely changed.
    cp -- "${TESTDATA}/source.go.txt" sources/staged.go
    git add sources/staged.go
    cp -- "${TESTDATA}/source.go.txt" 'sources/untracked file.go'

    # Ignored Go files must remain untouched.
    printf 'ignored.go\n' >.gitignore
    printf 'not Go source\n' >sources/ignored.go

    cd sources

    run_cli fmt -since HEAD -w .

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]
    cmp -- "${TESTDATA}/since-formatted.go.txt" "${renamed}"
    cmp -- "${TESTDATA}/since-formatted.go.txt" unstaged.go
    cmp -- "${TESTDATA}/formatted.go.txt" staged.go
    cmp -- "${TESTDATA}/formatted.go.txt" 'untracked file.go'
    cmp -- "${TESTDATA}/source.go.txt" 'pure rename.go'
    [ "$(<untouched.go)" = 'not Go source' ]
    [ "$(<ignored.go)" = 'not Go source' ]
    [ ! -e deleted.go ]
}

@test "fmt -since skips deletion-only changes and prints no unchanged files" {
    cp -- "${TESTDATA}/source.go.txt" example.go
    printf '// deleted comment\n' >>example.go
    prepare_git_repository

    # Remove only the comment. No surviving source line should be selected.
    cp -- "${TESTDATA}/source.go.txt" example.go

    run_cli fmt -since HEAD .

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]
    cmp -- "${TESTDATA}/source.go.txt" example.go
}

@test "fmt -since preserves the boundary before an unchanged closing line" {
    printf 'package example\nfunc old() (\nstring,\nfloat64,\n) { panic(0) }\n' >example.go
    prepare_git_repository

    # Change the signature while leaving the closing parenthesis line untouched.
    printf 'package example\nfunc changed() (\nbool,\nint,\n) { panic(0) }\n' >example.go
    cp -- example.go expected.txt

    run_cli fmt -since HEAD -w example.go

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]
    cmp -- expected.txt example.go
}

@test "fmt -since handles binary attributes and a symlinked checkout without reading unrelated files" {
    # Mark Go files as binary to exercise forced text diffs.
    mkdir repository
    cd repository
    printf 'package example\n' >example.go
    printf '*.go -diff\n' >.gitattributes
    prepare_git_repository
    cp -- "${TESTDATA}/source.go.txt" example.go

    # An unreadable file outside the requested path must not block formatting.
    mkdir unrelated
    printf 'package unrelated\n' >unrelated/unreadable.go
    chmod 000 unrelated/unreadable.go

    # Resolve directory symlinks, but keep source file symlinks distinct from their targets.
    ln -s example.go alias.go
    ln -s "${PWD}" ../checkout
    cd ../checkout

    run_cli fmt -since HEAD example.go

    [ "${status}" -eq 0 ]
    [ "${output}" = "$(<"${TESTDATA}/formatted.go.txt")"$'\n' ]
    [ "${stderr}" = "" ]

    run_cli fmt -since HEAD -w alias.go

    [ "${status}" -eq 0 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "" ]
    cmp -- "${TESTDATA}/source.go.txt" example.go
}

@test "fmt -since rejects stdin and empty refs with status 2" {
    prepare_git_repository
    local mode
    for mode in omitted dash; do
        if [ "${mode}" = omitted ]; then
            run_cli fmt -since HEAD <"${TESTDATA}/source.go.txt"
        else
            run_cli fmt -since HEAD - <"${TESTDATA}/source.go.txt"
        fi

        [ "${status}" -eq 2 ]
        [ "${output}" = "" ]
        [ "${stderr}" = 'goform fmt: -since requires a path' ]
    done

    run_cli fmt -since= .

    [ "${status}" -eq 2 ]
    [ "${output}" = "" ]
    [ "${stderr}" = "invalid value \"\" for flag -since: -since requires a nonempty Git ref
$(<"${TESTDATA}/fmt-help.txt")" ]
}

@test "since reports unavailable refs and repositories for both commands" {
    prepare_lint_module
    local command
    for command in fmt lint; do
        run_cli "${command}" -since HEAD .

        [ "${status}" -eq 2 ]
        [ "${output}" = "" ]
        # Git supplies the repository path and driver-specific usage follows.
        [[ "${stderr}" == *'not a git repository'* ]]
    done

    # Git now has a repository, but the requested ref still does not exist.
    prepare_git_repository
    for command in fmt lint; do
        run_cli "${command}" -since missing-ref .

        [ "${status}" -eq 2 ]
        [ "${output}" = "" ]
        [[ "${stderr}" == *'git rev-parse:'* ]]
    done
}

@test "lint -since suppresses old findings and reports changed lines including tests" {
    # Put an existing finding in the baseline.
    printf 'module cli.example/test\n' >go.mod
    printf 'package example\n\nfunc old() (int, int, int) { return 0, 0, 0 }\n' >example.go
    prepare_git_repository

    # Changing its source line makes the existing finding reportable.
    printf 'package example\n\nfunc old() (int, int, int) { return 1, 0, 0 }\n' >example.go

    run_cli lint -since HEAD

    [ "${status}" -eq 3 ]
    [ "${output}" = "" ]
    [[ "${stderr}" == "${BATS_TEST_TMPDIR}/example.go:3:"* ]]

    # Commit the change so the finding is excluded from the next comparison.
    git add example.go
    git commit -qm 'change old result'

    run_cli lint -since=HEAD -c 1 -json

    [ "${status}" -eq 0 ]
    [ "${output}" = $'{}\n' ]
    [ "${stderr}" = "" ]

    # Add a new finding beside the unchanged one.
    printf '\nfunc changed() (int, int, int) { return 0, 0, 0 }\n' >>example.go

    run_cli lint -since HEAD

    [ "${status}" -eq 3 ]
    [ "${output}" = "" ]
    [[ "${stderr}" == "${BATS_TEST_TMPDIR}/example.go:5:"* ]]
    [[ "${stderr}" != *$'\n'* ]]

    # Make both ordinary functions baseline code before adding a test-only finding.
    git add example.go
    git commit -qm 'add changed signature'

    printf 'package example\n\nfunc added() (int, int, int) { return 0, 0, 0 }\n' >example_test.go

    run_cli lint -since HEAD .

    [ "${status}" -eq 3 ]
    [ "${output}" = "" ]
    [[ "${stderr}" == "${BATS_TEST_TMPDIR}/example_test.go:3:"* ]]
    [[ "${stderr}" != *$'\n'* ]]
}

@test "lint -since uses physical lines and preserves JSON output" {
    printf 'module cli.example/test\n' >go.mod
    printf 'package example\n' >example.go
    prepare_git_repository
    printf 'package example\n\n//line virtual.go:500\nfunc added() (int, int, int) { return 0, 0, 0 }\n' >>example_test.go

    run_cli lint -since HEAD -json .

    [ "${status}" -eq 0 ]
    [[ "${output}" == *'virtual.go:500'* ]]
    [ "${stderr}" = "" ]
}

@test "lint -since preserves package load errors when no lines changed" {
    prepare_lint_module
    prepare_git_repository

    run_cli lint -since HEAD ./...

    [ "${status}" -eq 1 ]
    [ "${output}" = "" ]
    [[ "${stderr}" == *'/nested/broken_test.go:'* ]]
}

@test "lint -since maps cgo findings back to physical source lines" {
    if [ "$(go env CGO_ENABLED)" != 1 ]; then
        skip 'cgo is disabled'
    fi

    # Give two functions the same logical location to test physical-line selection.
    printf 'module cli.example/test\n' >go.mod
    printf 'package example\n\nimport "C"\n\n//line virtual.go:500:1\nfunc oldname() (int, int, error) { panic(0) }\n//line virtual.go:500:1\nfunc before() (int, int, error) { panic(0) }\n' >example.go
    prepare_git_repository

    # Change only the second function's physical source line.
    sed 's/func before/func changed/' example.go >changed.txt
    cp -- changed.txt example.go

    run_cli lint -since HEAD .

    [ "${status}" -eq 3 ]
    [ "${output}" = "" ]
    [[ "${stderr}" == *'/virtual.go:500:'* ]]
    [[ "${stderr}" != *$'\n'* ]]

    git add example.go
    git commit -qm 'change cgo signature'

    # An inline import lets cgo shift columns on the function's physical line.
    printf 'package example\nimport "C"; func inline() (int, int, error) { panic(0) }\n' >example.go

    run_cli lint -since HEAD .

    [ "${status}" -eq 3 ]
    [ "${output}" = "" ]
    [[ "${stderr}" == "${BATS_TEST_TMPDIR}/example.go:2:"* ]]
    [[ "${stderr}" != *$'\n'* ]]

    # Combine the cgo rewrite with an authored inline line directive.
    printf 'package example\nimport /*line other.go:30:1*/ "C"; func inline() (int, int, error) { panic(0) }\n' >example.go

    run_cli lint -since HEAD .

    [ "${status}" -eq 3 ]
    [ "${output}" = "" ]
    [[ "${stderr}" == *'/other.go:30:'* ]]
    [[ "${stderr}" != *$'\n'* ]]
}

@test "lint -since treats an untransformed cgo marker as ordinary source" {
    printf 'module cli.example/test\n' >go.mod
    printf '// Code generated by cmd/cgo; DO NOT EDIT.\n\npackage example\n' >example.go
    prepare_git_repository
    printf '\nfunc changed() (int, int, error) { panic(0) }\n' >>example.go

    run_cli lint -since HEAD .

    [ "${status}" -eq 3 ]
    [ "${output}" = "" ]
    [[ "${stderr}" == "${BATS_TEST_TMPDIR}/example.go:5:"* ]]
    [[ "${stderr}" != *$'\n'* ]]

    printf '// Code generated by cmd/cgo; DO NOT EDIT.\n\n//line /missing/source.go:1:1\npackage example\nfunc changed() (int, int, error) { panic(0) }\n' >example.go

    run_cli lint -since HEAD .

    [ "${status}" -eq 3 ]
    [ "${output}" = "" ]
    [[ "${stderr}" == '/missing/source.go:2:'* ]]
    [[ "${stderr}" != *$'\n'* ]]
}

run_cli() {
    bats_require_minimum_version 1.5.0
    run --keep-empty-lines --separate-stderr "${GOFORM_BIN}" "$@"
}

prepare_directory() {
    mkdir nested
    cp -- "${TESTDATA}/source.go.txt" example.go
    sed 's/package example/package nested/' "${TESTDATA}/source.go.txt" >nested-original.txt
    sed 's/package example/package nested/' "${TESTDATA}/formatted.go.txt" >nested-formatted.txt
    cp -- nested-original.txt nested/example.go
    printf 'not Go source\n' >.hidden.go
    printf 'not Go source\n' >notes.txt
}

assert_directory_files() {
    cmp -- "${TESTDATA}/$1" example.go
    if [ "$1" = source.go.txt ]; then
        cmp -- nested-original.txt nested/example.go
    else
        cmp -- nested-formatted.txt nested/example.go
    fi
    [ "$(<.hidden.go)" = 'not Go source' ]
    [ "$(<notes.txt)" = 'not Go source' ]
}

prepare_lint_module() {
    printf 'module cli.example/test\n' >go.mod
    printf 'package example\n' >example.go
    mkdir nested
    printf 'package nested\n' >nested/example.go
    printf 'package nested\n\nfunc broken(\n' >nested/broken_test.go
}

prepare_git_repository() {
    export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
    git -c init.templateDir= init -qb main
    git config user.name 'CLI tests'
    git config user.email cli@example.invalid
    git config commit.gpgsign false
    git add .
    git commit -qm base --allow-empty
}
