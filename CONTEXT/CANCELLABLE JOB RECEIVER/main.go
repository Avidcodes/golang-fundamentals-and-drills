package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func worker(ctx context.Context, jobs <-chan string) {
	for {
		select {
			case <-ctx.Done():
				return
			case job,ok := <-jobs:
				if !ok {
					return
				}

				select {
				case <-ctx.Done():
					return
				case <-time.After(90 * time.Millisecond):
					fmt.Println(job)
				}
			}
		}
}

func main() {
	jobs := []string{"Read File", "Accept Payment", "Print Receipt", "Write Invoice", "Send Message", "Credit Receipient", "Debit Sender", "Check Idempotency", "Write to Database", "Respond to Server"}
	jobsCh := make(chan string)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var wg sync.WaitGroup

	go func() {
		<-time.After(300 * time.Millisecond)
		cancel()
	}()

	wg.Go(func() {worker(ctx, jobsCh)})

	go func() {
		defer close(jobsCh)
		for _,job := range jobs {
			select {
			case <-ctx.Done():
				return
			case jobsCh <- job:
			}
		}
	}()
	wg.Wait()
	fmt.Println("Program Completed")

}
