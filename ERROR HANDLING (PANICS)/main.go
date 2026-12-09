package main

import "fmt"

func divide(a int, b int) int {
	return a / b
}

func main() {
	fmt.Println(divide(2, 0))
	panic("This caused a crash")
}
