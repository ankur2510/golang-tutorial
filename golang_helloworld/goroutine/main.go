package main

import (
	"fmt"
	"time"
)

func sayHello() {
	fmt.Println("Hello World!!")
	time.Sleep(100 * time.Millisecond) // added timed waiting
	fmt.Println("Hello function ended sucessfully")
}
func sayHi() {
	fmt.Println("Hii !!")
}
func main() {
	// program starts with main func call
	// execution is done line by line top to bottom
	// for concurrent execution if other function completes in main program ends
	fmt.Println("Learning GoRoutines")
	go sayHello() // concurrent execution
	sayHi()
	// added some wait for go function to execute
	time.Sleep(1000 * time.Millisecond)
}
