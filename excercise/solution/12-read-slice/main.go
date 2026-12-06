package main

// 12. Read a slice safely
//
// Read an integer `n`, then read `n` integers into a slice created with `make([]int, n)`. Print the slice.
//
// Before creating the slice, reject a negative `n` with `Count cannot be negative` and stop. Allow `n == 0`. Check each scan for errors.
//
// | Input | Output |
// | --- | --- |
// | `4 10 20 30 40` | `[10 20 30 40]` |
// | `0` | `[]` |
// | `-2` | `Count cannot be negative` |
// | `3 10 hello 30` | `Invalid input` |
//
// Think about it: why must the negative-count check happen before `make`?
//
// Add import "fmt" below these comments when you start using fmt.
// Keep the function names and signatures so the supplied tests can call them.

func main() {
	// TODO: Scan and validate n before make, scan each element, then print the slice.
}
