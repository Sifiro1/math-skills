package operations

import "math"

func StandardDeviation(numbers []float64) float64 {
	variance := Variance(numbers)

	return math.Sqrt(variance)
}