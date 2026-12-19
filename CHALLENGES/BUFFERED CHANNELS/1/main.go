package main

import "fmt"

func sendInt(ch chan int) {

	vals := []int{10, 20, 30, 40}

	for _, i := range vals {
		ch <- i
	}

	close(ch)
}

func main() {
	ch := make(chan int, 3)

	go sendInt(ch)

	for v := range ch {
		fmt.Println(v)
	}
}
