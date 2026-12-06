package main

import (
	"testing"
)

func TestFunctions(t *testing.T) {
	if got := area(7, 4); got != 28 {
		t.Errorf("area(7, 4): got %v, want %v", got, 28)
	}
	if got := perimeter(7, 4); got != 22 {
		t.Errorf("perimeter(7, 4): got %v, want %v", got, 22)
	}
	if got := area(5, 5); got != 25 {
		t.Errorf("area(5, 5): got %v, want %v", got, 25)
	}
	if got := perimeter(5, 5); got != 20 {
		t.Errorf("perimeter(5, 5): got %v, want %v", got, 20)
	}
}
