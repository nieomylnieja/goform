#!/usr/bin/env bash

set -euo pipefail

if [[ $# != 1 || ($1 != check && $1 != write) ]]; then
	printf 'Usage: %s check|write\n' "$0" >&2
	exit 2
fi

is_generated() {
	awk '
		/^package[[:space:]]/ { exit }
		/^\/\/ Code generated .* DO NOT EDIT\.\r?$/ { generated = 1; exit }
		END { exit !generated }
	' "$1"
}

work_dir=$(mktemp -d)
trap 'rm -rf -- "$work_dir"' EXIT

go build -o "$work_dir/goform" ./cmd/goform
git ls-files -z --cached --others --exclude-standard -- \
	'*.go' ':(exclude,glob)**/testdata/**' ':(exclude,glob)**/vendor/**' >"$work_dir/files"

status=0
while IFS= read -r -d '' file; do
	if [[ ! -f $file || -L $file ]] || is_generated "$file"; then
		continue
	fi

	"$work_dir/goform" fmt -- "$file" >"$work_dir/formatted"
	if cmp -s -- "$file" "$work_dir/formatted"; then
		continue
	fi
	if [[ $1 == write ]]; then
		cat -- "$work_dir/formatted" >"$file"
	else
		printf 'goform would reformat %s\n' "$file" >&2
		status=1
	fi
done <"$work_dir/files"

if ((status != 0)); then
	printf 'Run just format-go to apply the formatting.\n' >&2
fi
exit "$status"
