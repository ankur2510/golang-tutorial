package main

import "fmt"

func main() {

	// name --> key marks --> value of type int
	studentMarks := make(map[string]int)
	// adding key-value pairs to the map
	studentMarks["Alice"] = 85
	studentMarks["Bob"] = 90
	studentMarks["Charlie"] = 78

	// // accessing values from the map
	// fmt.Println("Marks of Alice:", studentMarks["Alice"])
	// fmt.Println("Marks of Bob:", studentMarks["Bob"])
	// fmt.Println("Marks of Charlie:", studentMarks["Charlie"])
	// fmt.Println("Student Marks:", studentMarks)
	// // remve key value pair from map
	// delete(studentMarks, "Bob")
	// fmt.Println("Student Marks after deletion:", studentMarks)
	// // check if a key exists in the map
	// grades, exists := studentMarks["David"]
	// if exists {
	// 	fmt.Println("Marks of David:", grades)
	// } else {
	// 	fmt.Println("David's marks not found")
	// }
	for index, value := range studentMarks {
		fmt.Printf("Student: %s, Marks: %d\n", index, value)
	}
	// // initliaze a map with values
	// studentMarks := map[string]int{
	// 	"Alice":   85,
	// 	"Bob":     90,
	// 	"Charlie": 78,
	// }
	// fmt.Println("Student Marks:", studentMarks)

}
