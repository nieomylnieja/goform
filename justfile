set shell := ["bash", "-c"]

bin_dir := "./bin"
scripts_dir := "./scripts"
app_name := "goform"
ldflags := "-s -w"
print_step := 'printf -- "------\n%s...\n"'

# Print this help message
[private]
default:
    @just --list

# Activate developer environment using devbox, run `just install-devbox` first if you don't have devbox installed
activate:
    devbox shell

# Install devbox binary
install-devbox:
    @{{ print_step }} "Installing devbox"
    curl -fsSL https://get.jetpack.io/devbox | bash

# Update devbox managed package versions
update-devbox:
    @{{ print_step }} "Update packages managed by devbox"
    devbox update

# Build goform binary
build:
    @{{ print_step }} "Building binary"
    mkdir -p {{ bin_dir }}
    go build -ldflags="{{ ldflags }}" -o {{ bin_dir }}/{{ app_name }} ./cmd/{{ app_name }}

# Install goform binary
install:
    @{{ print_step }} "Installing binary"
    go install -ldflags="{{ ldflags }}" ./cmd/{{ app_name }}

# Build and release the binaries
release:
    @{{ print_step }} "Releasing binary"
    goreleaser release --snapshot --clean

# Run unit and CLI tests
test: test-unit test-cli

# Run all unit tests
test-unit:
    @{{ print_step }} "Running unit tests"
    go test -race -cover ./...

# Run CLI tests, optionally passing Bats options
[positional-arguments]
test-cli *args: build
    @{{ print_step }} "Running CLI tests"
    bats "$@" tests/cli

# Run benchmark tests
test-benchmark:
    @{{ print_step }} "Running benchmark tests"
    go test -bench=. -benchmem ./...

# Produce test coverage report and inspect it in browser
test-coverage:
    @{{ print_step }} "Running test coverage report"
    go test -coverprofile=coverage.out ./...
    go tool cover -html=coverage.out

# Run all checks
check: check-vet check-lint check-goform check-spell check-trailing check-markdown check-generate check-vulnerabilities

# Run 'go vet' on the whole project
check-vet:
    @{{ print_step }} "Running go vet"
    go vet ./...

# Run golangci-lint all-in-one linter with configuration defined inside .golangci.yml
check-lint:
    @{{ print_step }} "Running golangci-lint"
    golangci-lint run

# Run goform's own lint rules
check-goform: build
    @{{ print_step }} "Running goform lint"
    {{ bin_dir }}/{{ app_name }} lint ./...

# Check spelling, rules are defined in cspell.json
check-spell:
    @{{ print_step }} "Verifying spelling"
    cspell --no-progress '**/**'

# Check for trailing whitespaces in any of the projects' files
check-trailing:
    @{{ print_step }} "Looking for trailing whitespaces"
    {{ scripts_dir }}/check-trailing-whitespaces.bash

# Check markdown files for potential issues with markdownlint
check-markdown:
    @{{ print_step }} "Verifying Markdown files"
    markdownlint '**/*.md' --ignore node_modules

# Check for potential vulnerabilities across all Go dependencies
check-vulnerabilities:
    @{{ print_step }} "Running govulncheck"
    go run golang.org/x/vuln/cmd/govulncheck@latest ./...

# Verify if the auto generated code has been committed
check-generate:
    @{{ print_step }} "Checking if generated code matches the provided definitions"
    {{ scripts_dir }}/check-generate.bash

# Auto generate files
generate: generate-go

# Generate Golang code
generate-go:
    @{{ print_step }} "Generating Golang code"
    go generate ./...

# Format files
format: format-go format-just

# Format Go files
format-go: build
    #!/usr/bin/env bash
    set -euo pipefail
    {{ print_step }} "Formatting Go files"
    golangci-lint fmt
    # Preserve intentional rule and CLI fixtures in testdata.
    git ls-files -z --cached --others --exclude-standard -- '*.go' ':(exclude,glob)**/testdata/**' |
        while IFS= read -r -d '' file; do
            if [[ -f "$file" ]]; then
                {{ bin_dir }}/{{ app_name }} fmt -w -- "$file"
            fi
        done
    # Normalize whitespace introduced by goform.
    golangci-lint fmt

# Format justfile
format-just:
    @{{ print_step }} "Formatting justfile"
    just --fmt --unstable
