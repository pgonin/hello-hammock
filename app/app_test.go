package app

import "testing"

func TestMessage(t *testing.T) {
	if got := Message(); got != "Hello, Hammock!" {
		t.Fatalf("got %q", got)
	}
}
