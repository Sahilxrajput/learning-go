package main

import (
	"testing"
)

func TestFunctions(t *testing.T) {
	if got := welcome("Maya", "Pune"); got != "Hello Maya from Pune!" {
		t.Errorf("welcome(\"Maya\", \"Pune\"): got %v, want %v", got, "Hello Maya from Pune!")
	}
	if got := welcome("Arun", "Delhi"); got != "Hello Arun from Delhi!" {
		t.Errorf("welcome(\"Arun\", \"Delhi\"): got %v, want %v", got, "Hello Arun from Delhi!")
	}
	if got := receipt("Notebook", 49.5); got != "Notebook costs 49.50" {
		t.Errorf("receipt(\"Notebook\", 49.5): got %v, want %v", got, "Notebook costs 49.50")
	}
	if got := receipt("Pen", 0); got != "Pen costs 0.00" {
		t.Errorf("receipt(\"Pen\", 0): got %v, want %v", got, "Pen costs 0.00")
	}
}
