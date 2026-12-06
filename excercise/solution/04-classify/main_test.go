package main

import (
	"testing"
)

func TestFunctions(t *testing.T) {
	if got := classify(12); got != "positive" {
		t.Errorf("classify(12): got %v, want %v", got, "positive")
	}
	if got := classify(-4); got != "negative" {
		t.Errorf("classify(-4): got %v, want %v", got, "negative")
	}
	if got := classify(0); got != "zero" {
		t.Errorf("classify(0): got %v, want %v", got, "zero")
	}
}
