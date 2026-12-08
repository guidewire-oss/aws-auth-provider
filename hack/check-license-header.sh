#!/usr/bin/env bash
set -euo pipefail

root=$(git rev-parse --show-toplevel)
header="$root/hack/boilerplate.go.txt"
lines=$(wc -l < "$header")
status=0
while IFS= read -r f; do
  if ! diff -qw <(head -n "$lines" "$root/$f") "$header" >/dev/null; then
    echo "missing or wrong license header: $f" >&2
    status=1
  fi
done < <(git -C "$root" ls-files '*.go')
exit $status
