#!/usr/bin/env bats
# Bats runs tests after it loads the file-local helpers.
# shellcheck disable=SC2218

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
