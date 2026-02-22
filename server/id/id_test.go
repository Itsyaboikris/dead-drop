// server/id/id_test.go
package id

import (
	"testing"
)

func TestGenerate_length(t *testing.T) {
	s, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	if len(s) < 12 {
		t.Errorf("len(Generate()) = %d, want at least 12", len(s))
	}
}

func TestGenerate_uniqueness(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 1000; i++ {
		s, err := Generate()
		if err != nil {
			t.Fatal(err)
		}
		if seen[s] {
			t.Errorf("duplicate ID %q", s)
		}
		seen[s] = true
	}
}
