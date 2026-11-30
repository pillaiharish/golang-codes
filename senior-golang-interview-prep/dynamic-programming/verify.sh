#!/usr/bin/env bash
set -euo pipefail

track_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
dp_go_bin="${DP_GO_BIN:-go}"
dp_gofmt_bin="${DP_GOFMT_BIN:-gofmt}"
"$dp_go_bin" version
count=0

for exercise in "$track_dir"/[0-9]*; do
    [[ -d "$exercise" ]] || continue
    solution="$exercise/solution"
    for required in README.md TRACE.md go.mod main.go main_test.go 01-recursion.go 02-memoization.go 03-tabulation.go; do
        if [[ ! -f "$solution/$required" ]]; then
            echo "Missing $solution/$required" >&2
            exit 1
        fi
    done
    unformatted="$("$dp_gofmt_bin" -l "$solution"/*.go)"
    if [[ -n "$unformatted" ]]; then
        echo "Run gofmt on: $unformatted" >&2
        exit 1
    fi
    echo "Checking $(basename -- "$exercise")"
    (
        cd -- "$solution"
        "$dp_go_bin" test ./...
        "$dp_go_bin" vet ./...
        "$dp_go_bin" run . >/dev/null
    )
    count=$((count + 1))
done

if [[ "$count" -eq 0 ]]; then
    echo "No numbered solution modules found" >&2
    exit 1
fi
echo "Verified $count modules: formatting, tests, vet, and runnable examples."
