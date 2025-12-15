package main 

import (
	"fmt"
	"os"
	"strings"
	"math-skills/operations"
	"strconv"
	"math"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Error: there are not enough arguments!")
		return 
	}

	dataSet := os.Args[1]

	content, _ := os.ReadFile(dataSet)

	lines := strings.Split(string(content), "\n")

	var numbers []float64 

	for _, line := range lines {
		if line == "" {
			continue
		}
		line = strings.TrimSpace(line)

		number, err := strconv.ParseFloat(line, 64) 

		if err != nil {
			fmt.Println("In the txt file there are elements which are not number") 
			return 
		}
		numbers = append(numbers, number)
	}

	if len(numbers) == 0 {
		fmt.Println("Error: the file is empty!")
		return 
	}

	average := operations.Average(numbers)
	fmt.Printf("Average: %v\n", math.Round(average))

	median := operations.Median(numbers)
	fmt.Printf("Median: %v\n", math.Round(median))

	variance := operations.Variance(numbers)
	fmt.Printf("Variance: %v\n", math.Round(variance))

	standard_deviation := operations.StandardDeviation(numbers)
	fmt.Printf("Standard Deviation: %v\n", math.Round(standard_deviation))
}