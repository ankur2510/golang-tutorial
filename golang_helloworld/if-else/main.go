package main

import "fmt"

func main() {
	x := 2
	if x > 1 {
		fmt.Println("x is greater than 1")
	} else {
		fmt.Println("x is not greater than 1")
	}

	z := 5
	if z > 10 {
		fmt.Println("z is greater than 10")
	} else if z > 3 {
		fmt.Println("z is greater than 3 but not greater than 10")
	} else {
		fmt.Println("z is not greater than 3")
	}
}
