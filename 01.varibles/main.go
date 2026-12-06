package main

import "fmt"

// func add(x int, y int) int {
func add(x, y int) int {
	return x + y
}

func concat(x, y string) string {
	return x + y
}

func conditional(age, salery int) string {
	if length := add(age, salery); length > 1 {
		fmt.Println("length is greater than 1")
	}

	if age > 18 {
		return "you are an adult"
	} else if age > 13 {
		return "you are teenager"
	} else {
		return "you are child"
	}
}

// a func can return a val that's the caller doesn't care about

//3. struct
type User struct{
	Name string
	age int
	email string
	isMarried bool
}

func main() {
	// val := add(10, 20)
	// fmt.Println(val)

	user := User{
		Name: "Sahil Rajput",
		age : 21,
		email : "sahilrazput18@gmail.com",
		isMarried : false,
	}

	fmt.Println(user)
}
