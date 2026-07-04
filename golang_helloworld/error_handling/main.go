package main

import "fmt"

//	func divide(a, b float64) (float64, error) {
//		if b == 0 {
//			return 0, fmt.Errorf("cannot divide by zero")
//		}
//		return a / b, nil
//	}
//
//	you can also return a string instead of an error type.
func divide(a, b float64) (float64, string) {
	if b == 0 {
		return 0, "cannot divide by zero"
	}
	return a / b, "nil"
}
func main() {
	fmt.Println("Errors in Gol")
	// result, err := divide(10, 2)
	// if err != nil {
	// 	fmt.Println("Error:", err)
	// } else {
	// 	fmt.Println("Result of division:", result)
	// }
	result, _ := divide(10, 0) // Ignoring the error for demonstration
	fmt.Println("Result of division:", result)
}
