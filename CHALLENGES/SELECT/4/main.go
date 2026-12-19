package main

import "fmt"

func main() {
	bufCh := make(chan int, 1)

	go func() {
		bufCh <- 10
		bufCh <- 20
	}()

	fmt.Println(<-bufCh)
	fmt.Println(<-bufCh)
}
