package main

import (
	"fmt"
	"net/url"
)

func main() {
	fmt.Println("Learning Url")
	myurl := "https://example.com:8080/path/to/resource?key1=value&key2=value2"

	parsedUrl, err := url.Parse(myurl) // parse string into url
	if err != nil {
		fmt.Println("Can't parse url", err)
		return
	}
	fmt.Printf("type of URL : %T\n", parsedUrl)
	fmt.Println("Scheme: ", parsedUrl.Scheme)
	fmt.Println("Host: ", parsedUrl.Host)
	fmt.Println("Path : ", parsedUrl.Path)
	fmt.Println("RawQuery :", parsedUrl.RawQuery)
	// Modifying Url Components
	parsedUrl.Path = "/newPath"
	parsedUrl.RawQuery = "username=iamprince"
	newUrl := parsedUrl.String()
	fmt.Println("new URL :: ", newUrl)

}
