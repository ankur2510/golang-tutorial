package main

import "fmt"

func main() {

	stock := []string{}
	fmt.Println("elements in stocks:", stock)
	fmt.Println("len of stocks", len(stock))
	fmt.Println("cap of stocks", cap(stock))
	stocks := make([]string, 0)
	fmt.Println("elements in stocks:", stocks)
	fmt.Println("len of stocks", len(stocks))
	fmt.Println("cap of stocks", cap(stocks))

	// // numbers := []int{1, 2, 3, 4, 5}
	// numbers := make([]int, 3, 5) // length of 3 and capacity of 5
	// fmt.Println("numbers slice:", numbers)
	// fmt.Println("length of numbers slice:", len(numbers))
	// fmt.Println("Capacity of slice:", cap(numbers))
	// numbers = append(numbers, 4, 5)
	// fmt.Println("numbers slice after appending:", numbers)
	// fmt.Println("length of numbers slice after appending:", len(numbers))
	// fmt.Println("Capacity of slice after appending:", cap(numbers))
	// numbers = append(numbers, 6) // this will exceed the capacity and create a new underlying array
	// fmt.Println("numbers slice after appending 6:", numbers)
	// fmt.Println("length of numbers slice after appending 6:", len(numbers))
	// fmt.Println("Capacity of slice after appending 6:", cap(numbers))
	// fmt.Println("numbers slice:", numbers)
	// fmt.Println("length of numbers slice:", len(numbers))
	// // appending to a slice
	// numbers = append(numbers, 6, 7, 8, 9, 10)
	// fmt.Println("numbers slice after appending:", numbers)
	// fmt.Println("length of numbers slice after appending:", len(numbers))
	// // creating an empty slice
	// price := []int{}
	// fmt.Println("price slice:", price)

}
