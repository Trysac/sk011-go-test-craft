package calc

import "testing"

func TestAdd(t *testing.T) {
	tests := []struct {
		name    string
		a, b, w int
	}{
		{"small", 1, 2, 3},
		{"same", 2, 2, 4},
		{"zero", 0, 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Add(tc.a, tc.b); got != tc.w {
				t.Errorf("got %d, want %d", got, tc.w)
			}
		})
	}
}
