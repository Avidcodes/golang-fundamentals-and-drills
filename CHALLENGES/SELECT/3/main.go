package main

import (
	"fmt"
	"time"
)

func process(resCh chan string) {
	time.Sleep(400 * time.Millisecond)
	resCh <- "API Response"
}

func main() {
	resCh := make(chan string)

	go process(resCh)

	select {
	case res := <-resCh:
		fmt.Println(res)
	case <-time.After(200 * time.Millisecond):
		fmt.Println("Request timed out")
	}
}
