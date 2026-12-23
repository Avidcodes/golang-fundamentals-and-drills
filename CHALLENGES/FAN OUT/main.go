package main

import (
	"fmt"
	"sync"
)

func main() {

	jobs := make(chan int, 8)
	done := make(chan struct{})
	var wg sync.WaitGroup

	for i := range 8 {
		jobs <- (i + 1)
	}

	close(jobs)

	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go func(workerId int) {
			defer wg.Done()
			for job := range jobs {
				fmt.Printf("Worker %d got Job %d\n", workerId, job)
			}
		}(i)
	}

	wg.Wait()
	close(done)

	<-done

}
