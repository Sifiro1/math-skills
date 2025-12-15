package operations  

func Average(numbers []float64) float64 {
	result := 0.0 

	for _, value := range numbers {
		result += value 
	}

	return result / float64(len(numbers))
}