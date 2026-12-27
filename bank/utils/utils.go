package utils

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ReadFloatFromFile(filename string) (float64, bool) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return 0.0, true // Default value if file can't be opened
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if scanner.Scan() {
		valueStr := strings.TrimSpace(scanner.Text())
		value, err := strconv.ParseFloat(valueStr, 64)
		if err != nil {
			fmt.Println("Error parsing stored value from file:", err)
			value = 1000.0 // Reset to default if parsing fails
		}
		return value, false // Return the parsed value and no error
	}

	return 0.0, true // Default value if no valid data is found
}

func WriteFloatToFile(filename string, value float64) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Error creating file:", err)
		return
	}
	defer file.Close()

	_, err = file.WriteString(fmt.Sprintf("%.2f", value))
	if err != nil {
		fmt.Println("Error writing value to file:", err)
	}
}
