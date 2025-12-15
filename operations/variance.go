package operations 

func Variance(numbers []float64) float64 {
	average := Average(numbers)

	counter := 0.0 

	for _, value := range numbers {
		square := (value - average) * (value - average)
		counter += square 
	}

	return counter / float64(len(numbers))
}