package main

import (
	"fmt"
	"time"
)

func main() {

	done := make(chan struct{})
	timer := time.NewTimer(100 * time.Millisecond)

	go func() {
		time.Sleep(300 * time.Millisecond)
		close(done)
	}()

	defer timer.Stop()

	select {
	case <-done:
		fmt.Println("Finished in time")
	case <-timer.C:
		fmt.Println("Timed out")
	}

}
