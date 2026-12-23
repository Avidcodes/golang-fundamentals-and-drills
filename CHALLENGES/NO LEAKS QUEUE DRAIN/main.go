package main

import (
	"fmt"
	"sync"
)

func main() {

	jobs := make(chan int, 4)
	results := make(chan int, 4)
	var wg sync.WaitGroup

	for i := range 4 {
		jobs <- (i + 1)
	}

	close(jobs)

	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go func(workerId int) {
			defer wg.Done()
			for job := range jobs {
				fmt.Printf("Worker %d got Job %d\n", workerId, job)
				results <- job * 10
			}
		}(i)
	}

	wg.Wait()
	close(results)

	for result := range results {
		fmt.Println(result)
	}

}
