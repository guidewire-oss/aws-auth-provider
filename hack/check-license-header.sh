#!/usr/bin/env bash
set -euo pipefail

root=$(git rev-parse --show-toplevel)
header="$root/hack/boilerplate.go.txt"
lines=$(wc -l < "$header")
status=0
while IFS= read -r -d '' f; do
  # A build constraint must come before the header, so skip it and the blank line after it.
  if ! diff -qw <(sed -e '1{/^\/\/go:build /d;}' "$root/$f" | sed -e '1{/^$/d;}' | head -n "$lines") "$header" >/dev/null; then
    echo "missing or wrong license header: $f" >&2
    status=1
  fi
done < <(git -C "$root" ls-files -z '*.go')
exit $status
