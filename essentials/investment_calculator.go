package main

import (
	"fmt"
	"math"
)

func get_amount() float64 {
	fmt.Print("Enter investment amount: ")
	var investmentAmount float64 = 0.0

	fmt.Scanln(&investmentAmount)
	fmt.Println("Amount: ", investmentAmount)
	return investmentAmount
}

func get_expected_return_rate() float64 {
	fmt.Print("Enter expected return rate: ")
	var expectedReturnRate float64 = 0.0
	fmt.Scanln(&expectedReturnRate)
	fmt.Println("Expected Return Rate: ", expectedReturnRate)
	return expectedReturnRate
}

func get_years() float64 {
	fmt.Print("Enter years: ")
	var years float64 = 0.0
	fmt.Scanln(&years)
	fmt.Println("Years: ", years)
	return years
}

func calculate_investment_returns(investmentAmount float64, years float64, interestRate float64) float64 {
	return investmentAmount * math.Pow((1+interestRate/100), years)
}

func main() {
	var amount float64 = get_amount()
	var expectedReturnRate float64 = get_expected_return_rate()
	var years float64 = get_years()
	// Shortcut to assign variable of type infered by go
	name := ""

	fmt.Println("Your name is %s", name)
	var totalReturns float64 = calculate_investment_returns(amount, years, expectedReturnRate)
	fmt.Println("Total Returns: ", totalReturns)
}
