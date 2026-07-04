package main

import (
	"fmt"
	"strings"
)

func main() {
	str := "Hello, World!"
	parts := strings.Split(str, ",")           // splits the string into a slice of substrings based on the delimiter ","
	fmt.Println("Parts:", parts)               // prints [Hello  World!]
	joined := strings.Join(parts, "-")         // joins the slice of substrings into a single string with the delimiter "-"
	fmt.Println("Joined:", joined)             // prints "Hello- World!"
	contains := strings.Contains(str, "World") // checks if the string contains the substring "World"
	fmt.Println("Contains 'World':", contains) // prints true
	upper := strings.ToUpper(str)              // converts the string to uppercase
	fmt.Println("Uppercase:", upper)           // prints "HELLO, WORLD!"
	lower := strings.ToLower(str)              // converts the string to lowercase
	fmt.Println("Lowercase:", lower)           // prints "hello, world!"
	// trimming whitespace from the string
	trimmed := strings.TrimSpace("   Hello, World!   ") // trims leading and trailing whitespace from the string
	fmt.Println("Trimmed:", trimmed)                    // prints "Hello, World!"

	str2 := "one two three two one"
	count := strings.Count(str2, "two")   // counts the number of occurrences of the substring "two"
	fmt.Println("Count of 'two':", count) // prints 2

	str4 := "Ankur"
	str5 := "Chakraborty"
	result := strings.Join([]string{str4, str5}, " ") // joins the two strings with a space in between
	fmt.Println("Joined strings:", result)            // prints "Ankur Chakraborty"
	// comparing two strings
	compare := strings.Compare(str4, str5) // compares two strings lexicographically
	fmt.Println("Compare:", compare)       // prints -1 (since "Ankur" < "Chakraborty" lexicographically)

}
