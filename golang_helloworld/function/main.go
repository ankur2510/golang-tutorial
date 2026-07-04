package main

import "fmt"

func simpleFunction() {
	fmt.Println("This is a simple function.")
}

// function with parameters and return value
// (the one present outside paranthesises is the return type)
func add(a, b int) int {
	return a + b
}

// function with named return value
func subtract(a, b int) (result int) {
	result = a - b
	return
}
func main() {
	fmt.Println("Hello, World!")
	simpleFunction()
	ans := add(5, 3)
	fmt.Println("The sum of 5 and 3 is:", ans)
	diff := subtract(5, 3)
	fmt.Println("The difference of 5 and 3 is:", diff)
}
