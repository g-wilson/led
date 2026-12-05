package clockstate_test

import (
	"testing"

	"github.com/g-wilson/led/internal/clockstate"
)

func TestStore(t *testing.T) {
	var s clockstate.Store[int]

	if _, ok := s.Snapshot(); ok {
		t.Fatal("expected no value before Set")
	}

	s.Set(1)
	s.Set(2)

	v, ok := s.Snapshot()
	if !ok || v != 2 {
		t.Fatalf("got (%d, %v), want (2, true)", v, ok)
	}
}

func TestMissing(t *testing.T) {
	if v, ok := clockstate.Missing[string]().Snapshot(); ok || v != "" {
		t.Fatalf("got (%q, %v), want (\"\", false)", v, ok)
	}
}

func TestFixed(t *testing.T) {
	if v, ok := clockstate.Fixed("a").Snapshot(); !ok || v != "a" {
		t.Fatalf("got (%q, %v), want (\"a\", true)", v, ok)
	}
}
