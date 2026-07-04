package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	// var name string
	// fmt.Println("Enter your name:")
	// fmt.Scan(&name)
	// fmt.Printf("Hello, %s! Welcome to Golang.\n", name)
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter your name: ")
	name, _ := reader.ReadString('\n') //  will read the input until a newline character is encountered
	fmt.Println("Hello, ", name, "Welcome to Golang!")
}
