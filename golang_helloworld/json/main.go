package main

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	Name    string `json:"name"`
	Age     int    `json:"age"`
	Email   string `json:"email"`
	IsAdult bool   `json:"isAdult"`
}

func main() {
	fmt.Println("Learning JSON ")

	p := Person{Name: "John", Age: 30, Email: "john@example.com", IsAdult: true}
	// fmt.Println("struct data of person", p)
	// conversion of struct to json known as Marshal
	jsonData, err := json.Marshal(p) // return byte and eror
	if err != nil {
		fmt.Println("Not able to convert struct to json", err)
		return
	}
	fmt.Println("JSON DATA :: ", string(jsonData))

	// unmarshalling conversion from bytes to struct
	// jsonData will be transformed into struct
	var personData Person
	err = json.Unmarshal(jsonData, &personData) // this will return only error
	if err != nil {
		fmt.Println("Error Unmarshilling", err)
		return
	}
	fmt.Println("person data is", personData)

}
