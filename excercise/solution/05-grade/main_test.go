package main

import (
	"testing"
)

func TestFunctions(t *testing.T) {
	if got := grade(-1); got != "Invalid score" {
		t.Errorf("grade(-1): got %v, want %v", got, "Invalid score")
	}
	if got := grade(0); got != "Try again" {
		t.Errorf("grade(0): got %v, want %v", got, "Try again")
	}
	if got := grade(49); got != "Try again" {
		t.Errorf("grade(49): got %v, want %v", got, "Try again")
	}
	if got := grade(50); got != "C" {
		t.Errorf("grade(50): got %v, want %v", got, "C")
	}
	if got := grade(74); got != "C" {
		t.Errorf("grade(74): got %v, want %v", got, "C")
	}
	if got := grade(75); got != "B" {
		t.Errorf("grade(75): got %v, want %v", got, "B")
	}
	if got := grade(89); got != "B" {
		t.Errorf("grade(89): got %v, want %v", got, "B")
	}
	if got := grade(90); got != "A" {
		t.Errorf("grade(90): got %v, want %v", got, "A")
	}
	if got := grade(100); got != "A" {
		t.Errorf("grade(100): got %v, want %v", got, "A")
	}
	if got := grade(101); got != "Invalid score" {
		t.Errorf("grade(101): got %v, want %v", got, "Invalid score")
	}
}
