// Package testutil supports the practice tests; learners do not need to edit it.
package testutil

import (
	"io"
	"os"
	"strings"
	"testing"
)

// Check runs a submission with supplied keyboard input and checks its output.
// Tests must not use t.Parallel because standard input and output are shared.
func Check(t *testing.T, run func(), input, want string) {
	t.Helper()
	in, err := os.CreateTemp(t.TempDir(), "input")
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	if _, err := in.WriteString(input); err != nil {
		t.Fatal(err)
	}
	if _, err := in.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	out, err := os.CreateTemp(t.TempDir(), "output")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	oldIn, oldOut := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = in, out
	defer func() { os.Stdin, os.Stdout = oldIn, oldOut }()
	run()
	if _, err := out.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(out)
	if err != nil {
		t.Fatal(err)
	}
	// Ignore whitespace differences, but require all words, values and labels.
	if strings.Join(strings.Fields(string(data)), " ") != strings.Join(strings.Fields(want), " ") {
		t.Errorf("input: %q\nwant: %q\ngot:  %q", input, want, string(data))
	}
}
