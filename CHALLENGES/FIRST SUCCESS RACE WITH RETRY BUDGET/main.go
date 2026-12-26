package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(result chan<- string, done <-chan struct{}, workerId int) {

	for range 3 {
		time.Sleep(20 * time.Millisecond)
		select {
		case result <- fmt.Sprintf("Worker: %d", workerId):
			return
		case <-done:
			return
		}
	}
}

func main() {

	result := make(chan string)
	timeout := time.NewTimer(1 * time.Millisecond)
	done := make(chan struct{})
	var wg sync.WaitGroup
	defer timeout.Stop()

	for i := 1; i <= 3; i++ {
		wg.Go(func() { worker(result, done, i) })
	}

	go func() {
		wg.Wait()
		close(result)
	}()

	select {
	case val, ok := <-result:
		if !ok {
			return
		}
		fmt.Println(val)
		close(done)
		wg.Wait()
	case <-timeout.C:
		fmt.Println("Time Ended")
		close(done)
		wg.Wait()
	}

}
