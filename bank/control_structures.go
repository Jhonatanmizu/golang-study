package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

var balance = 1000.0

func clearScreen() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Unable to clear the screen: %v\n", err)
	}
}

func controlStructures() {
	age := 20
	if age >= 18 {
		fmt.Println("You are an adult.")
	} else {
		fmt.Println("You are a minor.")
	}

	dayOfWeek := 3
	switch dayOfWeek {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	case 4:
		fmt.Println("Thursday")
	case 5:
		fmt.Println("Friday")
	case 6:
		fmt.Println("Saturday")
	case 7:
		fmt.Println("Sunday")
	default:
		fmt.Println("Invalid day of the week.")
	}

	for i := 1; i <= 5; i++ {
		fmt.Println("Iteration:", i)
	}

	count := 0
	for count < 5 {
		fmt.Println("Count:", count)
		count++
	}

	for i := 1; i <= 10; i++ {
		if i == 5 {
			fmt.Println("Breaking the loop at iteration:", i)
			break
		}
		fmt.Println("Iteration:", i)
	}

	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			continue
		}
		fmt.Println("Odd Iteration:", i)
	}
}

func showMenu() {
	fmt.Println("Menu:")
	fmt.Println("What do you want to do?")
	fmt.Println("1. Check balance")
	fmt.Println("2. Deposit money")
	fmt.Println("3. Transfer money")
	fmt.Println("4. Withdraw money")
	fmt.Println("5. Exit")
}

func readAmount(scanner *bufio.Scanner) (float64, bool) {
	fmt.Print("Enter amount: ")
	if !scanner.Scan() {
		return 0, false
	}

	amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
	if err != nil || amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		fmt.Println("Invalid amount. Please enter a positive number.")
		return 0, false
	}
	return amount, true
}

func handleOption(option int, scanner *bufio.Scanner) bool {
	switch option {
	case 1:
		fmt.Printf("Your balance is: %.2f\n", balance)
	case 2:
		fmt.Println("Type the amount you want to deposit:")
		amount, ok := readAmount(scanner)
		if !ok {
			return true
		}
		balance += amount
		fmt.Printf("Deposited %.2f. New balance: %.2f\n", amount, balance)
	case 3:
		fmt.Println("Type the amount you want to transfer:")
		amount, ok := readAmount(scanner)
		if !ok {
			return true
		}
		if amount > balance {
			fmt.Println("Insufficient funds.")
			return true
		}
		balance -= amount
		fmt.Printf("Transferred %.2f. New balance: %.2f\n", amount, balance)
	case 4:
		fmt.Println("Type the amount you want to withdraw:")
		amount, ok := readAmount(scanner)
		if !ok {
			return true
		}
		if amount > balance {
			fmt.Println("Insufficient funds.")
			return true
		}
		balance -= amount
		fmt.Printf("Withdrew %.2f. New balance: %.2f\n", amount, balance)
	case 5:
		fmt.Println("Exiting...")
		return false
	default:
		fmt.Println("Invalid option. Please try again.")
	}
	return true
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		showMenu()
		fmt.Print("Enter your option: ")
		if !scanner.Scan() {
			return
		}

		option, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
		if err != nil {
			fmt.Println("Invalid option. Please enter a number.")
			continue
		}
		if !handleOption(option, scanner) {
			return
		}
	}
}
