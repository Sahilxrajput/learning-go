package main

// 9. Embedded structs
//
// Define `Person` with `Name string` and `Age int`. Define `Employee` that embeds `Person` and adds `Salary float64`.
//
// Create an employee and print the name through `employee.Name`. Print the same name through `employee.Person.Name`. Increase the salary by `2500` and print it with two decimal places.
//
// Example: starting salary `30000` becomes `32500.00`.
//
// Think about it: how does accessing the embedded name differ from accessing the nested city in question 8?
//
// Add import "fmt" below these comments when you start using fmt.
// Keep the function names and signatures so the supplied tests can call them.

// TODO: Define Person, then embed it in Employee alongside Salary.

func main() {
	// TODO: Use Name: "Maya", Age: 25, Salary: 30000.
	// Print employee.Name and employee.Person.Name on separate lines.
	// Increase Salary by 2500 and print just the new salary with two decimals.
}
