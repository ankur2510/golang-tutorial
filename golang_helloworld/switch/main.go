package main

import "fmt"

func main() {

	day := 3
	// basic switch statement applied on single value expression is day
	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	case 4:
		fmt.Println("Thursday")
	default:
		fmt.Println("Invalid day")
	}
	month := "January"
	// switch with multiple cases applied on expression month
	switch month {
	case "January", "February", "December":
		fmt.Println("It's a winter month")
	case "March", "April", "May":
		fmt.Println("It's a spring month")
	case "June", "July", "August":
		fmt.Println("It's a summer month")
	case "September", "October", "November":
		fmt.Println("It's a fall month")
	default:
		fmt.Println("Invalid month")
	}

	// switch with no expression, using conditions directly
	temperature := 25
	switch {
	case temperature < 0:
		fmt.Println("It's freezing")
	case temperature >= 0 && temperature < 20:
		fmt.Println("It's cold")
	case temperature >= 20 && temperature < 30:
		fmt.Println("It's warm")
	case temperature >= 30:
		fmt.Println("It's hot")
	default:
		fmt.Println("Invalid temperature")
	}
}
