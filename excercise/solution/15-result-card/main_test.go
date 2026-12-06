package main

import (
	"learning-go-practice/solution/testutil"
	"testing"
)

func TestOutput(t *testing.T) {
	cases := []struct{ input, want string }{
		{"Maya 3 80 65 90\n", "Name: Maya\nSubjects: 3\nTotal: 235\nHighest: 90\nLowest: 65\nResult: Pass"},
		{"Maya 3 80 45 90\n", "Name: Maya\nSubjects: 3\nTotal: 215\nHighest: 90\nLowest: 45\nResult: Needs practice"},
		{"Maya 1 50\n", "Name: Maya\nSubjects: 1\nTotal: 50\nHighest: 50\nLowest: 50\nResult: Pass"},
		{"Maya 1 0\n", "Name: Maya\nSubjects: 1\nTotal: 0\nHighest: 0\nLowest: 0\nResult: Needs practice"},
		{"Maya 0\n", "Subject count must be positive"},
		{"Maya -2\n", "Subject count must be positive"},
		{"Maya 1 101\n", "Invalid mark"},
		{"Maya 1 -1\n", "Invalid mark"},
		{"Maya 1 bad\n", "Invalid input"},
		{"Maya no\n", "Invalid input"},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) { testutil.Check(t, main, tc.input, tc.want) })
	}
}
func TestFunctions(t *testing.T) {
	if got := totalMarks([]int{80, 65, 90}); got != 235 {
		t.Errorf("totalMarks([]int{80, 65, 90}): got %v, want %v", got, 235)
	}
	if got := totalMarks([]int{50}); got != 50 {
		t.Errorf("totalMarks([]int{50}): got %v, want %v", got, 50)
	}
	if got := totalMarks([]int{}); got != 0 {
		t.Errorf("totalMarks([]int{}): got %v, want %v", got, 0)
	}
}
