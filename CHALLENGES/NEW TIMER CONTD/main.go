package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(jobChan chan int, done chan struct{}, id int) {

	for {
		select {
		case job, ok := <-jobChan:
			if !ok {
				return
			}
			time.Sleep(70 * time.Millisecond)
			fmt.Println(job, "Worker:", id)
		case <-done:
			return
		}
	}

}

func main() {
	jobChan := make(chan int, 10)
	done := make(chan struct{})
	allDone := make(chan struct{})
	timer := time.NewTimer(500 * time.Millisecond)
	defer timer.Stop()
	nofGoroutine := 3
	var wg sync.WaitGroup

	for val := range 10 {
		jobChan <- (val + 1)
	}
	close(jobChan)

	for i := 1; i <= nofGoroutine; i++ {
		wg.Go(func() { worker(jobChan, done, i) })
	}

	go func() {
		wg.Wait()
		close(allDone)
	}()

	select {
	case <-allDone:
		fmt.Println("All Done")
	case <-timer.C:
		fmt.Println("Time Up")
		close(done)
		wg.Wait()
	}

}
