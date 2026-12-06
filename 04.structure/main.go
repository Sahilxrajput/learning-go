package main
import "fmt"


type Address struct { City, Country string }

type User struct {
    Name string
    Age int
    Address Address
}

type Employee struct {
    User
    Salary float64
}

func example() {
	a := Address{City:"Varanasi", Country:"India"} // Struct literal
	fmt.Println("Address: " + a.City + ", " + a.Country)

    u := User{Name:"Alex", Age:21, Address:Address{City:"Varanasi", Country:"India"}} // Nested struct literal
	fmt.Println(u)

    e := Employee{User:u, Salary:50000} 
    fmt.Println(e)

    temporary := struct { Name string }{Name:"Alex"} // Anonymous struct: struct that don't have a name. define and use it in the same place, and can be used only once
    fmt.Println(temporary) 
}

func main() {
}