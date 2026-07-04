package main

import "fmt"

func main() {
	// // basic for loop
	// for i := 0; i < 5; i++ {
	// 	fmt.Println("Numbers is:", i)
	// }

	// // infinite loop
	// counter := 0
	// for {
	// 	fmt.Println("Counter is:", counter)
	// 	counter++
	// 	if counter >= 5 {
	// 		break // exit the loop when counter reaches 5
	// 	}
	// }
	numbers := []int{1, 2, 3, 4, 5}
	// for range loop to iterate over a slice
	for index, value := range numbers {
		fmt.Printf("Index: %d, Value: %d\n", index, value)
	}
	// for range loop to iterate over a string
	str := "Hello, Go!"
	for index, char := range str {
		fmt.Printf("Index: %d, Character: %c\n", index, char)
	}
}
