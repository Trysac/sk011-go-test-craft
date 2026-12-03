package async

import "testing"

func TestRun(t *testing.T) {
	errc := make(chan error, 1)
	go func() { errc <- Run() }()
	if err := <-errc; err != nil {
		t.Fatal(err)
	}
}
