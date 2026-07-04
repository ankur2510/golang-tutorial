package main

import "fmt"

type Person struct {
	FirstName string
	LastName  string
	Age       int
	Contact   Contact
}
type Contact struct {
	Phone string
	Email string
}

func main() {
	// creating an instance of the Person struct
	contact := Contact{
		Phone: "123-456-7890",
		Email: "ck@example.com",
	}
	var person Person
	person.FirstName = "Charlie"
	person.LastName = "Kelly"
	person.Age = 35
	person.Contact = contact
	fmt.Println("Person: details", person)
	fmt.Println("Contact details: ", person.Contact)

}
