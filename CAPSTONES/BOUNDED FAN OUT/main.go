package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(jobsChan <-chan int, resultsChan chan<- int, done chan struct{}) {

	for {
		select {
		case job, ok := <-jobsChan:
			if !ok {
				return
			}
			time.Sleep(20 * time.Millisecond)
			select {
			case resultsChan <- (job * 2):
			case <-done:
				return
			}
		case <-done:
			return
		}

	}

}

func main() {

	// VARIABLES
	jobNum := 12
	workerSize := 4
	jobsChan := make(chan int)
	resultsChan := make(chan int)
	timer := time.NewTimer(50 * time.Millisecond)
	defer timer.Stop()
	done := make(chan struct{})
	var wg sync.WaitGroup
	// END OF VARIABLES

	go func() {
		for job := range jobNum {
			select {
			case jobsChan <- (job + 1):
			case <-done:
				return
			}
		}

		close(jobsChan)
	}()

	for i := 1; i <= workerSize; i++ {
		wg.Go(func() { worker(jobsChan, resultsChan, done) })
	}

	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	for {
		select {
		case result, ok := <-resultsChan:
			if !ok {
				fmt.Println("ALl Jobs finished")
				return
			}
			fmt.Println(result)
		case <-timer.C:
			fmt.Println("Time Exhausted")
			close(done)
			wg.Wait()
			return
		}
	}
}
