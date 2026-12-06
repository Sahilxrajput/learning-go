package main

// 15. Mini project: student result card
//
// Combine input, structs, functions, formatting, slices, and loops.
//
// 1. Define a `Student` struct with `Name string` and `Marks []int`.
// 2. Read a single-word name and an integer subject count.
// 3. If the count is zero or negative, print `Subject count must be positive` and stop.
// 4. Create the marks slice and read each mark. If scanning fails, print `Invalid input` and stop. If a mark is below `0` or above `100`, print `Invalid mark` and stop.
// 5. Write `totalMarks(marks []int) int` to calculate the total using a loop. You can use `len(marks)` as the loop's upper bound.
// 6. Print the name, subject count, total, highest mark, and lowest mark. Print `Pass` if every mark is at least `50`; otherwise print `Needs practice`.
//
// Input:
//
// ```text
// Maya 3 80 65 90
// ```
//
// Output:
//
// ```text
// Name: Maya
// Subjects: 3
// Total: 235
// Highest: 90
// Lowest: 65
// Result: Pass
// ```
//
// Also check `Maya 3 80 45 90` (`Needs practice`), `Maya 1 50` (`Pass`), `Maya 0` (invalid count), and `Maya 1 101` (invalid mark).
//
// Passing a slice into a function combines two things you have already used separately. No files, timers, maps, or extra packages are needed.
//
// Add import "fmt" below these comments when you start using fmt.
// Keep the function names and signatures so the supplied tests can call them.

// TODO: Define Student with Name string and Marks []int.

func totalMarks(marks []int) int {
	// TODO: Add the marks using an indexed loop.
	return 0
}

func main() {
	// TODO: Read and validate the student details, then print the complete result card.
}
