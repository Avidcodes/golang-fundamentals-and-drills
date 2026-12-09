package main

import "fmt"

// SUM OF N NUMBER OF NUMBERS FUNCTION

func sum(numbers ...int) int {
	total := 0
	for _, number := range numbers {
		total += number
	}

	return total
}

func main() {
	fmt.Println(sum(1, 2, 3, 4, 5))
}
