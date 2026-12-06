package main

import "fmt"

func main() {
	name := "sahil rajput"
	age := 21
	salery := 1000.5

	//fmt.printf() //prints a formatted string to standard out
	// %v by deafault(use for all types), %s -> for strings, %d -> for integers, %f -> for float, %.2f -> for 2 decimal places after point, %t -> for boolean

	//fmt.Sprintf() //returns the formatted string

	fmt.Printf("hii %s, your age is %d and your salery is %.2f\n", name, age, salery)
	msg := fmt.Sprintf("hii %s, your age is %d and your salery is %.2f", name, age, salery)

	fmt.Print("=====================\n")
	fmt.Println(msg)

}
