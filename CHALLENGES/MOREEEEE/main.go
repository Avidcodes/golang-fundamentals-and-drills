package main

import (
	"fmt"
	"time"
)

func worker(id int, lat time.Duration, ch chan int) {
	time.Sleep(lat)

	defer func() {
		ch <- id
	}()

}

func coordinator(ch chan int, done chan struct{}, count int) {

	for range count {
		id := <-ch
		fmt.Printf("Worker %d completed\n", id)
	}
	done <- struct{}{}
}

func main() {

	ch := make(chan int, 5)
	done := make(chan struct{})

	for i := range 5 {
		t := time.Duration((i+1)*100) * time.Millisecond
		go worker(i+1, t, ch)
	}

	go coordinator(ch, done, 5)

	select {
	case <-done:
		fmt.Println("All Workers Completed")
	case <-time.After(900 * time.Millisecond):
		fmt.Println("Program Exited")
	}

}
