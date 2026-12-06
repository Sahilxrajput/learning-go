package main

import (
	"learning-go-practice/solution/testutil"
	"testing"
)

func TestOutput(t *testing.T) {
	cases := []struct{ input, want string }{
		{"4 10 20 30 40\n", "[10 20 30 40]"},
		{"0\n", "[]"},
		{"-2\n", "Count cannot be negative"},
		{"3 10 hello 30\n", "Invalid input"},
		{"no\n", "Invalid input"},
		{"2 1\n", "Invalid input"},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) { testutil.Check(t, main, tc.input, tc.want) })
	}
}
