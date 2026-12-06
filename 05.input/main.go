package main

import "fmt"

func main() {

	var n int

	_, err := fmt.Scan(&n)

	if err != nil {
		fmt.Println("Invalid input")
		return
	}

	nums := make([]int, n)

	for i := 0; i < n; i++ {
		_, err := fmt.Scan(&nums[i])

		if err != nil {
			fmt.Println("Invalid input")
			return
		}
	}

	fmt.Println(nums)

}
