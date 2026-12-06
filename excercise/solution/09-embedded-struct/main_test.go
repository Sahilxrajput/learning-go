package main

import (
	"learning-go-practice/solution/testutil"
	"testing"
)

func TestOutput(t *testing.T) {
	cases := []struct{ input, want string }{
		{"\n", "Maya\nMaya\n32500.00"},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) { testutil.Check(t, main, tc.input, tc.want) })
	}
}
