package main

import (
	"learning-go-practice/solution/testutil"
	"testing"
)

func TestOutput(t *testing.T) {
	cases := []struct{ input, want string }{
		{"\n", "Over budget: 110"},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) { testutil.Check(t, main, tc.input, tc.want) })
	}
}
func TestFunctions(t *testing.T) {
	if got := add(60, 50); got != 110 {
		t.Errorf("add(60, 50): got %v, want %v", got, 110)
	}
	if got := add(40, 60); got != 100 {
		t.Errorf("add(40, 60): got %v, want %v", got, 100)
	}
	if got := add(-5, 2); got != -3 {
		t.Errorf("add(-5, 2): got %v, want %v", got, -3)
	}
}
