package main

import (
	"errors"
	"fmt"
	"sync"
)

type Result struct {
	Job   int
	Value int
	Err   error
}

func main() {

	jobs := make(chan int, 10)
	results := make(chan Result, 10)
	var wg sync.WaitGroup

	for i := range 10 {
		jobs <- (i + 1)
	}
	close(jobs)

	for i := 1; i <= 3; i++ {
		wg.Go(func() {
			for job := range jobs {
				if job == 7 {
					results <- Result{Job: job, Value: job * 2, Err: errors.New("job failed")}
				} else {
					results <- Result{Job: job, Value: job * 2, Err: nil}
				}
			}
		})
	}

	wg.Wait()
	n := len(results)
	close(results)

	success := 0
	for result := range results {
		if result.Err != nil {
			fmt.Printf("Error, Job: %d\n", result.Job)
		} else {
			success++
			fmt.Printf("Job %d Successful...Value: %d\n", result.Job, result.Value)
		}
	}

	fmt.Printf("Summary:\nJobs Processed: %d\nSuccessful: %d\nFailed: %d\n", n, success, (n - success))

}
