package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Result struct {
	File string
	Completed bool
}

func worker(fileCh chan string, ctx context.Context, resultCh chan Result) {
	for {
		select {
		case <-ctx.Done():
			return
		case file, ok := <-fileCh:
			if !ok {
				return
			}
			for range 5 {
				select {
				case <-ctx.Done():
					resultCh <- Result{File: file, Completed: false}
						return
				case <-time.After(70 * time.Millisecond):
				}
			}
		resultCh <- Result{File: file, Completed: true}
		}
	}
}

func main() {

	var wg sync.WaitGroup
	var secWg sync.WaitGroup
	ctx, cancel := context.WithTimeout(context.Background(), 500 * time.Millisecond)
	defer cancel()
	resultCh := make(chan Result)
	files := []string{"File 1", "File 2", "File 3", "File 4", "File 5", "File 6", "File 7", "File 8", "File 9", "File 10"}
	fileCh := make(chan string)
	completed := 0
	interrupted := 0

	for i := 1; i < 4; i++{
		wg.Go(func() {worker(fileCh, ctx, resultCh)})
	}

	all := 0
	secWg.Go(func() {
		for result := range resultCh {
			if result.Completed {
				completed++
			} else {
				interrupted++
			}
		}
	})

	sendLoop:
	for _,file := range files {
		select {
		case <- ctx.Done():
			break sendLoop
		case fileCh <- file:
			all++
		}

	}
	close(fileCh)

	wg.Wait()
	close(resultCh)
	secWg.Wait()

	fmt.Printf("%.2f%% of all Jobs\n", (float64(all) / float64(len(files))) * 100)
	fmt.Printf("FINAL REPORT\nJobs Started: %d\nJobs Completed: %d\nJobs Interrupted: %d", all, completed, interrupted)
}
