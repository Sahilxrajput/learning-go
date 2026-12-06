package main

import (
	"learning-go-practice/solution/testutil"
	"testing"
)

func TestOutput(t *testing.T) {
	cases := []struct{ input, want string }{
		{"5 8 2 10 -3 4\n", "Smallest: -3\nLargest: 10"},
		{"3 -8 -2 -10\n", "Smallest: -10\nLargest: -2"},
		{"1 7\n", "Smallest: 7\nLargest: 7"},
		{"0\n", "No numbers"},
		{"-1\n", "Count cannot be negative"},
		{"2 3 bad\n", "Invalid input"},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) { testutil.Check(t, main, tc.input, tc.want) })
	}
}
