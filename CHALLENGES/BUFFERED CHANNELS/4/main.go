package main

import "fmt"

func send(ch chan int) {
	nums := []int{10, 20, 30}

	for _, num := range nums {
		ch <- num
	}

	close(ch)
}

func main() {
	ch := make(chan int, 2)

	go send(ch)

	for v := range ch {
		fmt.Println(v)
	}
}
