# Testing

- Run `go run ./scripts/check`; it runs `go test` over every package and fails below 80 % total
  statement coverage.
- Test files: `gtc_test.go`, `testdata/clean/add_test.go`, `testdata/plan/lib_test.go`, `testdata/r01/neg/add_test.go`, `testdata/r01/pos/add_test.go`, `testdata/r02/neg/add_test.go`, `testdata/r02/pos/add_test.go`, `testdata/r03/neg/add_test.go`, `testdata/r03/pos/add_test.go`, `testdata/r04/neg/helper_test.go`, `testdata/r04/pos/helper_test.go`, `testdata/r05/neg/sleep_test.go`, `testdata/r05/pos/sleep_test.go`, `testdata/r06/neg/add_test.go`, `testdata/r06/pos/add_test.go`, `testdata/r07/neg/split_test.go`, `testdata/r07/pos/split_test.go`, `testdata/r08/neg/config_test.go`, `testdata/r10/neg/async_test.go`, `testdata/r10/pos/async_test.go`.
- Tests use only fixtures under `testdata/` or files written to `t.TempDir()`; there is no network,
  no clock dependency and no live model call, so results are deterministic.
- A new rule needs a fixture that triggers it and one that does not, plus an exit-code assertion.
