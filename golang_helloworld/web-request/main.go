package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {
	fmt.Println("Web-services working")
	res, err := http.Get("https://jsonplaceholder.typicode.com/todos/1")

	if err != nil {
		fmt.Println("Error getting Get response", err)
		return
	}
	defer res.Body.Close()                   // close the resources prevent leakage of resources
	fmt.Printf("Type of response %T\n", res) // getting response type
	//read the response
	data, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error reading response ", err)
		return
	}
	fmt.Println("response", string(data))

}
