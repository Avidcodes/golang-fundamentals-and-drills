package main

import "fmt"

func main() {
	jobs := make(chan int, 3)

	go func() {
		vals := []int{1, 2, 3}

		for _, val := range vals {
			if val == 1 {
				jobs <- val
				close(jobs)
			} else {
				jobs <- val
			}
		}

	}()

	for job := range jobs {
		fmt.Println(job)
	}
}
