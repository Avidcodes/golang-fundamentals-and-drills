package main

import (
	"fmt"
	"time"
)

func run(ch chan int) {
	for i := range 5 {
		if (i+1)%2 == 0 {
			ch <- i + 1
			time.Sleep(time.Millisecond * 1000)
		} else {
			ch <- i + 1
		}
	}

	close(ch)
}

func main() {
	ch := make(chan int, 2)

	go run(ch)

	for v := range ch {
		fmt.Println(v)
	}
}
