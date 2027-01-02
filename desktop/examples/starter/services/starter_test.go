//go:build !js

package services

import (
	"runtime"
	"testing"
)

func TestGreet(t *testing.T) {
	s := &StarterService{}
	for _, name := range []string{"", " \t\n "} {
		if _, err := s.Greet(name); err == nil {
			t.Errorf("expected empty name %q to be rejected", name)
		}
	}
	got, err := s.Greet("  Linear 🖥  ")
	if err != nil {
		t.Fatal(err)
	}
	if got.Message != "Hello, Linear 🖥!" || got.Platform != runtime.GOOS || got.Architecture != runtime.GOARCH || got.GoVersion != runtime.Version() {
		t.Fatalf("unexpected greeting: %+v", got)
	}
}
