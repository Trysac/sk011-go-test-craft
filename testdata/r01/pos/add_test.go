package calc

import "testing"

func TestAdd(t *testing.T) {
	if Add(1, 2) != 3 {
		t.Error("1+2")
	}
	if Add(2, 2) != 4 {
		t.Error("2+2")
	}
	if Add(0, 0) != 0 {
		t.Error("0+0")
	}
}
