package async

import "testing"

func TestRun(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := Run(); err != nil {
			t.Fatal(err)
		}
	}()
	<-done
}
