# Table-driven tests

## Shape

```go
func TestAdd(t *testing.T) {
	tests := []struct {
		name    string
		a, b    int
		want    int
	}{
		{name: "small", a: 1, b: 2, want: 3},
		{name: "zero", a: 0, b: 0, want: 0},
		{name: "negative", a: -1, b: -2, want: -3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Add(tc.a, tc.b); got != tc.want {
				t.Errorf("Add(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}
```

## Checklist

- One `name` per case, written as a short phrase: it appears in `go test -run 'TestAdd/zero'`.
- Use field names in the literals when the struct has more than three fields.
- `t.Errorf` keeps going; `t.Fatalf` stops the subtest. Use `Fatalf` only when later checks cannot run.
- Put error cases in the same table with a `wantErr bool` field.
- A map table (`map[string]struct{...}`) names cases by key, but runs them in random order.

## Helpers

```go
func assertEqual(t *testing.T, got, want int) {
	t.Helper() // failures point at the caller, not at this line
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
```

## Parallel subtests

```go
for _, tc := range tests {
	tc := tc // needed when go.mod says go 1.21 or older
	t.Run(tc.name, func(t *testing.T) {
		t.Parallel()
		...
	})
}
```

From Go 1.22 each iteration has its own variable and the rebind is no longer needed.

## Comparing structs and slices

`reflect.DeepEqual` returns only true or false. Print both values: `t.Errorf("got %v, want %v", got, want)`, or print a diff produced by a compare helper.
