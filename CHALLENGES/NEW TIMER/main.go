package main

import (
	"fmt"
	"time"
)

func main() {
	done := make(chan struct{})
	timer := time.NewTimer(80 * time.Millisecond)

	defer timer.Stop()
	go func() {
		time.Sleep(400 * time.Millisecond)
		fmt.Println("Goroutine finished sleeping")
		close(done)
	}()

	select {
	case <-done:
		fmt.Println("Logged in")
	case <-timer.C:
		fmt.Println("Login timed out")
	}
}
