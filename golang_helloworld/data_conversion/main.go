package main

import (
	"fmt"
	"strconv"
)

func main() {
	var a int = 10
	var b float64 = float64(a)                      // converting int to float64
	fmt.Printf("Value of a: %d and type: %T", a, a) // prints 10
	fmt.Printf("Value of b: %f and type: %T", b, b) // prints 10.000000 and type: float64

	str := strconv.Itoa(a)                                // converting int to string
	fmt.Printf("Value of str: %s and type: %T", str, str) // prints "10" and type: string

	str2 := "20"
	num, err := strconv.Atoi(str2) // converting string to int
	if err != nil {
		fmt.Println("Error converting string to int:", err)
	} else {
		fmt.Printf("Value of num: %d and type: %T", num, num) // prints 20 and type: int
	}

	num_float := "3.14"
	num_f, _ := strconv.ParseFloat(num_float, 64)               // converting string to float64
	fmt.Printf("Value of num_f: %f and type: %T", num_f, num_f) // prints 3.140000 and type: float64
}
