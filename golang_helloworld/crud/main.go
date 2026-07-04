package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

type Todo struct {
	UserID    int    `json:"userId"`
	Id        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func performGetRequest() {

	fmt.Println("Learning crud get")
	res, err := http.Get("https://jsonplaceholder.typicode.com/todos/1")

	if err != nil {
		fmt.Println("Error getting Get response", err)
		return
	}
	if res.StatusCode != http.StatusOK {
		fmt.Println("Error in geeting response: ", res.Status)
		return
	}
	defer res.Body.Close()                   // close the resources prevent leakage of resources
	fmt.Printf("Type of response %T\n", res) // getting response type
	//read the response
	// data, err := ioutil.ReadAll(res.Body)
	// if err != nil {
	// 	fmt.Println("Error reading response ", err)
	// 	return
	// }
	// fmt.Println("response", string(data))
	// read the data response in struct

	var todo Todo
	// err = json.NewDecoder(res.Body).Decode(&todo) // newDecoder will decode object into normal object
	// if err != nil {
	// 	fmt.Println("Error in decoding ", err)
	// 	return
	// }
	data, err := ioutil.ReadAll(res.Body)
	err = json.Unmarshal(data, &todo)
	if err != nil {
		fmt.Println("Error Unmarshilling", err)
		return
	}

	fmt.Println("todo: ", todo)

}
func performPostRequest() {
	todo := Todo{
		UserID:    23,
		Title:     "Prince Kumar",
		Completed: true,
	}
	// convert struct to JSON
	jsonData, err := json.Marshal(todo)
	if err != nil {
		fmt.Println("Error Marshalling", err)
		return
	}
	// conver jsonData (bytes) into string
	jsonString := string(jsonData)
	jsonReader := strings.NewReader(jsonString)
	myUrl := "https://jsonplaceholder.typicode.com/todos"
	// send post request

	res, err := http.Post(myUrl, "application/json", jsonReader)
	if err != nil {
		fmt.Println("Error sending request: ", err)
		return
	}

	defer res.Body.Close()
	//read the response
	data, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error reading response ", err)
		return
	}
	fmt.Println("Response code ::", res.Status)
	fmt.Println("Response from post rquest:", string(data))

}
func performPutRequest() {
	todo := Todo{
		UserID:    23,
		Title:     "Prince Kumar Golang",
		Completed: true,
	}
	// convert struct to JSON
	jsonData, err := json.Marshal(todo)
	if err != nil {
		fmt.Println("Error Marshalling", err)
		return
	}
	// conver jsonData (bytes) into string
	jsonString := string(jsonData)
	jsonReader := strings.NewReader(jsonString)
	const myUrl = "https://jsonplaceholder.typicode.com/todos/1"
	// create put request ::
	req, err := http.NewRequest(http.MethodPut, myUrl, jsonReader)
	if err != nil {
		fmt.Println("Error creating PUT Request: ", err)
		return
	}
	// set content type
	req.Header.Set("Content-type", "application/json")
	// send the request
	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		fmt.Println("Error in sending request ", err)
		return
	}
	defer res.Body.Close()
	//read the response
	data, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error reading response ", err)
		return
	}
	fmt.Println("Response code ::", res.Status)
	fmt.Println("Response from post rquest:", string(data))
}
func performDeleteRequest() {
	const myUrl = "https://jsonplaceholder.typicode.com/todos/1"
	// create Delete request :: no need of jsonReader and set content in headers
	req, err := http.NewRequest(http.MethodDelete, myUrl, nil)
	if err != nil {
		fmt.Println("Error creating PUT Request: ", err)
		return
	}
	// send the request
	client := http.Client{}
	res, err := client.Do(req)
	if err != nil {
		fmt.Println("Error in sending request ", err)
		return
	}
	defer res.Body.Close()
	//read the response
	data, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error reading response ", err)
		return
	}
	fmt.Println("Response code ::", res.Status)
	fmt.Println("Response from post rquest:", string(data)) // data will be empty

}
func main() {
	// performGetRequest()
	// performPostRequest()
	// performPutRequest()
	performDeleteRequest()

}
