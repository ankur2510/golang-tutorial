package main

import (
	"fmt"
	"os"
)

func main() {
	// // this will create a new file or truncate the exidting one
	// file, err := os.Create("example.txt")
	// if err != nil {
	// 	fmt.Println("Issue in creating file")
	// 	return
	// }
	// defer file.Close() // important to free resource
	// content := " hello world"
	// // write a content in file
	// _, error := io.WriteString(file, content+"\n") // will return bytes and string
	// if error != nil {
	// 	fmt.Println("Error in Writing to file", error)
	// }

	// fmt.Println("Successfully created a file")

	// Read content from file through ioutil package:
	content, err := os.ReadFile("example.txt")
	if err != nil {
		fmt.Println("Error while reading file", err)
		return
	}
	fmt.Println(string(content))

	//    read through buffer
	// file, err := os.Open("example.txt")
	// if err != nil {
	// 	fmt.Println("Error in opening file", err)
	// 	return
	// }
	// defer file.Close()
	// buffer := make([]byte, 1024)
	// // read the file content into buffer
	// for {  
	// 	n, err := file.Read(buffer)
	// 	if err == io.EOF {
	// 		break
	// 	}
	// 	if err != nil {
	// 		fmt.Println("Error in reading file", err)
	// 	}
	// 	//  Process read content
	// 	fmt.Println(string(buffer[:n]))

	// }

}
