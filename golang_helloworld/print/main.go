package main

import "fmt"

func main() {
	age := 30
	name := "Alice"
	height := 5.6

	fmt.Println("Name:", name, "Age:", age, "Height:", height)
	fmt.Println("ln adds spaces in between parameters")
	fmt.Println("Hello world! ln prints text in next line ")
	fmt.Printf("age is %d", age)
	fmt.Printf("height is %.2f\n", height)
	fmt.Printf("Name is of type %T\n", name)
	fmt.Printf("Name is %s\n", name)
	fmt.Printf("Age is %d  Height is %.2f and name is %s\n", age, height, name)
	fmt.Printf("In printf ,\n is used to print in new line and \t is used to add tab space")
}
