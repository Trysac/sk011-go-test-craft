package text

import (
	"reflect"
	"testing"
)

func TestSplit(t *testing.T) {
	got := Split("a,b")
	want := []string{"a", "b"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Split() = %v, want %v", got, want)
	}
}
