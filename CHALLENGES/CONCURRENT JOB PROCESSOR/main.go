package main

import (
	"fmt"
	"sync"
)

func worker(jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {

	defer wg.Done()

	for val := range jobs {
		results <- (val * 2)
	}

}

func main() {

	jobs := make(chan int, 6)
	results := make(chan int)

	var wg sync.WaitGroup

	for i := range 6 {
		jobs <- (i + 1)
	}
	close(jobs)

	for range 3 {
		wg.Add(1)
		go worker(jobs, results, &wg)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for res := range results {
		fmt.Println(res)
	}

	fmt.Println("All jobs processed")

}
