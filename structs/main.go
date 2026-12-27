package main

import (
	"fmt"
)

type user struct {
	firstName string
	lastName  string
	birthdate string
}

func (u *user) printUserInfo() {
	fmt.Printf("User Information:\n")
	fmt.Printf("First Name: %s\n", u.firstName)
	fmt.Printf("Last Name: %s\n", u.lastName)
	fmt.Printf("Birthdate: %s\n", u.birthdate)
}

func (u *user) clearUserData() {
	u.firstName = ""
	u.lastName = ""
	u.birthdate = ""
}

func newUser(firstName, lastName, birthdate string) (*user, bool) {

	isNotEmpty := false

	if firstName != "" || lastName != "" || birthdate != "" {
		isNotEmpty = true
	}

	if !isNotEmpty {
		fmt.Println("Error: All fields must be filled.")
		return nil, true
	}
	return &user{
		firstName: firstName,
		lastName:  lastName,
		birthdate: birthdate,
	}, false
}

func getUserData(prompt string) string {
	var input string
	fmt.Print(prompt)
	fmt.Scanln(&input)
	return input
}

func main() {
	firstName := getUserData("Enter your first name: ")
	lastName := getUserData("Enter your last name: ")
	birthdate := getUserData("Enter your birth date: ")
	createUser, err := newUser(firstName, lastName, birthdate)

	if err {
		return
	}

	createUser.printUserInfo()
	createUser.clearUserData()
	createUser.printUserInfo() // This will show cleared data
}
