package main

import (
	"learning-go-practice/solution/testutil"
	"testing"
)

func TestOutput(t *testing.T) {
	cases := []struct{ input, want string }{
		{"6 3 -2 0 7 -1 0\n", "Sum: 7\nPositive: 2\nNegative: 2\nZero: 2"},
		{"0\n", "Sum: 0\nPositive: 0\nNegative: 0\nZero: 0"},
		{"3 -3 -2 -1\n", "Sum: -6\nPositive: 0\nNegative: 3\nZero: 0"},
		{"-1\n", "Count cannot be negative"},
		{"2 1 bad\n", "Invalid input"},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) { testutil.Check(t, main, tc.input, tc.want) })
	}
}
