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
	// Not be able to change the value of a constant
	const exchange_rate = 4.5
	amount := get_amount()
	expectedReturnRate := get_expected_return_rate()
	years := get_years()
	// Shortcut to assign variable of type infered by go
	name := "Jhonatan"

	fmt.Println("Your name is", name)
	totalReturns := calculate_investment_returns(amount, years, expectedReturnRate)
	fmt.Println("Total Returns: ", totalReturns)

	// Print the exchange rate
	fmt.Println("Exchange rate: ", exchange_rate)
	fmt.Println("Total Returns in USD: ", totalReturns/exchange_rate)

	inflationRate := 10.0
	realTotalReturns := totalReturns / math.Pow(1+inflationRate/100, years)
	fmt.Println("Real Total Returns: ", realTotalReturns)
}
