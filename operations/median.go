package operations

import "sort"

func Median(numbers []float64) float64 {
	sort.Float64s(numbers)

	length := len(numbers)

	if length % 2 == 1 {
		return numbers[length/2]
	} else {
		return (numbers[length/2] + numbers[(length/2)-1])/2.0
	}
	return -1
}