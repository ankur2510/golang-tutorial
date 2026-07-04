package main

import (
	"fmt"
	"time"
)

func main() {
	// currentTime := time.Now()                                               // gets the current date and time
	// fmt.Printf("Current time: %s and type: %T\n", currentTime, currentTime) // prints the current time and its type
	// // formatting time
	// // formattedTime := currentTime.Format("2006-01-02 15:04:05")                    // formats the time in a specific layout
	// formattedTime := currentTime.Format("02-01-2006 03:04:05 PM")                 // formats the time in a different layout
	// fmt.Printf("Formatted time: %s and type: %T\n", formattedTime, formattedTime) // prints the formatted time and its type

	// parsing time
	layout_str := "02-01-2006" // layout for parsing the time string
	timeString := "25-10-2026"
	parsedTime, err := time.Parse(layout_str, timeString) // parses the time string into a time.Time object
	if err != nil {
		fmt.Println("Error parsing time:", err)
	} else {
		fmt.Printf("Parsed time: %s and type: %T\n", parsedTime, parsedTime) // prints the parsed time and its type
	}
}
