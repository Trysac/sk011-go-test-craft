#!/bin/sh
# Full local validation: format, vet, build, unit and e2e tests, lite scripts, determinism.
set -eu
cd "$(dirname "$0")/.."
gofmt_out=$(gofmt -l *.go)  # testdata holds a deliberately broken file
[ -z "$gofmt_out" ] || { echo "gofmt needed: $gofmt_out" >&2; exit 1; }
go vet ./...
mkdir -p bin
go build -o bin/gtc .
go test -count=1 ./...
# determinism through the real binary: two runs, byte-identical
set -- testdata/r01/pos testdata/r02/pos testdata/r03/pos testdata/r04/pos testdata/r05/pos \
  testdata/r06/pos testdata/r07/pos testdata/r08/pos testdata/r09/pos testdata/r10/pos
./bin/gtc lint "$@" --format json > bin/run1.json || [ $? -eq 1 ]
./bin/gtc lint "$@" --format json > bin/run2.json || [ $? -eq 1 ]
cmp bin/run1.json bin/run2.json
# exit codes through the real binary
./bin/gtc lint testdata/clean > /dev/null
rc=0; ./bin/gtc lint testdata/r05/pos > /dev/null || rc=$?
[ "$rc" -eq 1 ] || { echo "expected exit 1, got $rc" >&2; exit 1; }
rc=0; ./bin/gtc lint testdata/broken > /dev/null 2>&1 || rc=$?
[ "$rc" -eq 2 ] || { echo "expected exit 2, got $rc" >&2; exit 1; }
# the tool lints its own tests cleanly
./bin/gtc lint . > /dev/null
# lite scripts: syntax, detection without the CLI, determinism
for f in skill/go-test-craft/scripts/*.sh; do sh -n "$f"; done
scan=skill/go-test-craft/scripts/scan.sh
expect() { # expect <rule> <path> <present|absent>
  out=$(sh "$scan" "$2" || true)
  if [ "$3" = present ]; then
    echo "$out" | grep -q "$1" || { echo "lite scan.sh missed $1 in $2" >&2; exit 1; }
  else
    if echo "$out" | grep -q "$1"; then echo "lite scan.sh false $1 in $2" >&2; exit 1; fi
  fi
}
expect SK011-R04 testdata/r04/pos present
expect SK011-R04 testdata/r04/neg absent
expect SK011-R05 testdata/r05/pos present
expect SK011-R05 testdata/r05/neg absent
expect SK011-R08 testdata/r08/pos present
expect SK011-R08 testdata/r08/neg absent
rc=0; sh "$scan" testdata/clean > /dev/null || rc=$?
[ "$rc" -eq 0 ] || { echo "lite scan.sh on clean exited $rc" >&2; exit 1; }
rc=0; sh "$scan" testdata/does-not-exist > /dev/null 2>&1 || rc=$?
[ "$rc" -eq 2 ] || { echo "lite scan.sh on a missing path exited $rc, want 2" >&2; exit 1; }
a=$(sh "$scan" testdata/r05/pos || true); b=$(sh "$scan" testdata/r05/pos || true)
[ "$a" = "$b" ] || { echo "lite scan.sh not deterministic" >&2; exit 1; }
echo "check: OK"
