#!/bin/sh
# scan.sh: quick Go test review without compiling anything.
# Usage: sh scan.sh <path> [path...]
# Checks SK011-R04 (helper without t.Helper), SK011-R05 (time.Sleep in a test)
# and SK011-R08 (parser without a Fuzz target).
# Output: one line per finding, "file:line: rule severity message", sorted.
# Exit codes: 0 no findings, 1 findings, 2 usage or unreadable path.
set -eu
if [ "$#" -eq 0 ]; then
  echo "usage: sh scan.sh <path> [path...]" >&2
  exit 2
fi
here=$(dirname "$0")
list=$(mktemp)
trap 'rm -f "$list"' EXIT HUP INT TERM
for p in "$@"; do
  if [ ! -e "$p" ] || [ ! -r "$p" ]; then
    echo "error: cannot read $p" >&2
    exit 2
  fi
  if [ -d "$p" ]; then
    find "$p" -mindepth 1 -type d \( -name vendor -o -name testdata -o -name '.*' \) -prune \
      -o -type f -name '*.go' -print >> "$list"
  else
    printf '%s\n' "$p" >> "$list"
  fi
done
files=$(LC_ALL=C sort -u "$list")
if [ -z "$files" ]; then
  exit 0
fi
out=$(printf '%s\n' "$files" | tr '\n' '\0' | xargs -0 awk -f "$here/scan.awk" | LC_ALL=C sort -t: -k1,1 -k2,2n -k3,3)
if [ -n "$out" ]; then
  printf '%s\n' "$out"
  exit 1
fi
exit 0
