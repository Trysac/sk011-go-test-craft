package worker

import (
	"testing"
	"time"
)

func TestStart(t *testing.T) {
	w := Start()
	time.Sleep(100 * time.Millisecond)
	if !w.Ready() {
		t.Fatal("worker not ready")
	}
}
