package main

import (
	"fmt"

	users "github.com/Jhonatanmizu/golang-study/structs/types"
)

func main() {
	user := users.User{
		FirstName: getUserData("Enter your first name: "),
		LastName:  getUserData("Enter your last name: "),
		Birthdate: getUserData("Enter your birth date: "),
	}

	printUserInfo(&user)
}

func printUserInfo(u *users.User) {
	fmt.Printf("User Information:\n")
	fmt.Printf("First Name: %s\n", u.FirstName)
	fmt.Printf("Last Name: %s\n", u.LastName)
	fmt.Printf("Birthdate: %s\n", u.Birthdate)
}

func getUserData(prompt string) string {
	var input string
	fmt.Print(prompt)
	fmt.Scanln(&input)
	return input
}
