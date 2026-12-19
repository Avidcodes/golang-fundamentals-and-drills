package main

import "fmt"

func squareAll(sl []int) chan int {

	ch := make(chan int, 1)

	for _, i := range sl {
		ch <- (i * i)
	}

	close(ch)
	return ch
}

func main() {

	nums := []int{2, 3, 4, 5}

	for v := range squareAll(nums) {
		fmt.Println(v)
	}

}
