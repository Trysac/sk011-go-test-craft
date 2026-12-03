package worker

import "testing"

func TestStart(t *testing.T) {
	w := Start()
	<-w.Done()
	if !w.Ready() {
		t.Fatal("worker not ready")
	}
}
