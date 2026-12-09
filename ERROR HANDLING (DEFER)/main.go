package main

import "fmt"

func division(a int, b int) int {
	err := recover()

	if err != nil {
		fmt.Println(err)
	}
	return a / b
}

func main() {
	defer division(4, 0)
}
