package profitcalculator

import "fmt"

func main() {
	revenue := 0.0
	expenses := 0.0
	taxRate := 13.7

	println("Type your revenue")
	fmt.Scan(&revenue)

	println("Type your expenses")
	fmt.Scan(&expenses)

	println("Tax rate is", taxRate)

	profit := revenue - expenses
	tax := profit * (taxRate / 100)
	finalProfit := profit - tax

	println("Profit: ", profit)
	println("Tax: ", tax)
	println("Final profit: ", finalProfit)

}
