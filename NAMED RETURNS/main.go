package main

import (
	"fmt"
	"slices"
)

func sum(nums ...int) (sum int, average float64, maximum int, minimum int) {
	for _, num := range nums {
		sum += num
	}
	
	length := len(nums)
	average = float64(sum) / float64(length)
	maximum = slices.Max(nums)
	minimum = slices.Min(nums)
	return
}

func main() {

	sum, average, max, min := sum(1, 2)
	fmt.Println(sum, average, max, min)

}