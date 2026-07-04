package main

import "fmt"

func modifyvalueByPointer(ptr *int) {
	*ptr = *ptr * 2
}

func main() {
	value := 10
	modifyvalueByPointer(&value)
	fmt.Println("Value after modification:", value) // prints 20
	// var a int = 10
	// var b *int = &a                 // b is a pointer to an int, and it holds the address of a
	// fmt.Println("Value of a:", a)   // prints 10
	// fmt.Println("Address of a:", b) // prints the memory address of a

	// c := []int{10, 20, 30}
	// d := &c // d is a pointer to a slice, and it holds the address of the slice header of c
	// fmt.Println("Slice c:", c)
	// fmt.Println("Address of c:", d)         // prints the memory address of the slice header
	// fmt.Println("Value at address d: ", *d) // data contains through the pointer d

	// var e *int = nil // default value of a pointer is nil
	// if e == nil {
	// 	fmt.Println("Value of e:", e) // prints nil
	// }

}
