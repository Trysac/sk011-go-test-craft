package config

import "testing"

func FuzzParseConfig(f *testing.F) {
	f.Add([]byte("name"))
	f.Fuzz(func(t *testing.T, data []byte) {
		if _, err := ParseConfig(data); err != nil {
			t.Skip()
		}
	})
}
