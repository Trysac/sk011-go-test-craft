# Fuzz targets

Native fuzzing exists since Go 1.18. Any exported function that parses `[]byte` or `string` is a candidate.

## Shape

```go
func FuzzParseConfig(f *testing.F) {
	f.Add([]byte("name = demo"))
	f.Add([]byte(""))
	f.Add([]byte("=\x00"))
	f.Fuzz(func(t *testing.T, data []byte) {
		cfg, err := ParseConfig(data)
		if err != nil {
			return // invalid input is fine; panics are not
		}
		// round-trip property when an encoder exists
		again, err := ParseConfig(cfg.Encode())
		if err != nil || again != cfg {
			t.Errorf("round trip changed %q: %v", data, err)
		}
	})
}
```

## Checklist

- Seed with real examples, the empty input and one malformed input.
- Assert a property: no panic, round trip, or "valid output parses again".
- Without `-fuzz`, `go test` runs only the seeds, so the target is cheap in CI.
- Run locally with `go test -run '^$' -fuzz FuzzParseConfig -fuzztime 30s`.
- Failing inputs land in `testdata/fuzz/FuzzParseConfig/`: commit them as regression cases.
