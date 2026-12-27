package pointers

import "fmt"

func updateAge(age *int) {
	*age += 1 // Increment the value at the pointer's address
}

func updateName(name *string) {
	*name = "Updated Name" // Change the value at the pointer's address
}

func pointerFunction() {
	fmt.Println("Pointer Function:")
}

func usingPointerFunction(functionPointer func()) {
	fmt.Println("Using Pointer Function:")
	functionPointer() // Call the function using the pointer
}

func main() {
	name := "John"
	age := 30

	// Create pointers to the variables
	namePtr := &name
	agePtr := &age

	// Print the values using pointers
	println("Name:", *namePtr)
	println("Age:", *agePtr)

	// Modify the values using pointers
	*namePtr = "Jane"
	*agePtr = 25

	// Print the modified values
	println("Modified Name:", *namePtr)
	println("Modified Age:", *agePtr)

	// Call functions to update values using pointers
	updateAge(agePtr)
	updateName(namePtr)

	// Print the updated values
	println("Updated Name:", *namePtr)
	println("Updated Age:", *agePtr)

	// Using function pointers
	usingPointerFunction(pointerFunction)
}
