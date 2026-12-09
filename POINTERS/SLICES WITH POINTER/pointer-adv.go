package main

import "fmt"

func test(pointerSlice []*int) {
	values := pointerSlice

	for _, value := range values {
		fmt.Println(*value)
	}
}

func main() {
	a := 5
	b := 7

	values := []*int{&a, &b}

	test(values)
}
