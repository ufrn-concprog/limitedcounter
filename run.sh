#!/bin/bash
# Run the compiled test N times and report the failure COUNT, not a stack trace.
N=${1:-5000}
cd "$(dirname "$0")"
go build -o counter counter.go || exit 1
fail=0
for i in $(seq 1 "$N"); do ./counter >/dev/null || fail=$((fail+1)); done
echo "passed $((N-fail)) of $N runs, failed $fail"
