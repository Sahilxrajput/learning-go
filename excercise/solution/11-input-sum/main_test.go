package main

import (
	"learning-go-practice/solution/testutil"
	"testing"
)

func TestOutput(t *testing.T) {
	cases := []struct{ input, want string }{
		{"8 12\n", "Sum: 20"},
		{"-5 2\n", "Sum: -3"},
		{"0 0\n", "Sum: 0"},
		{"8 hello\n", "Invalid input"},
		{"hello\n", "Invalid input"},
		{"8\n", "Invalid input"},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) { testutil.Check(t, main, tc.input, tc.want) })
	}
}
