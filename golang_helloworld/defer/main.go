package main

import "fmt"

func add(a, b int) int {
	return a + b
}
func main() {
	fmt.Println("Start of Program")
	data := add(5, 6)
	// this will print at the end
	defer fmt.Println("DATA IS :: ", data)
	defer fmt.Println("Middle of the program")

	fmt.Println("End of the program")
}
