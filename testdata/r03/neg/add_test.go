package calc

import "testing"

func TestAdd(t *testing.T) {
	tests := []struct {
		name    string
		a, b, w int
	}{
		{"small", 1, 2, 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := Add(tc.a, tc.b); got != tc.w {
				t.Errorf("got %d, want %d", got, tc.w)
			}
		})
	}
}
