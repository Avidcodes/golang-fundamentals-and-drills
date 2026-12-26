package main

import (
	"context"
	"fmt"
	"sync"
)

func worker(id int, ctx context.Context) {
	<-ctx.Done()
	fmt.Printf("Worker %d exited\n", id)
}
func main() {
	var wg sync.WaitGroup
	ctx, cancel := context.WithCancel(context.Background())

	for i := 1; i < 6; i++ {
		wg.Go(func() {worker(i, ctx)})
	}

	cancel()
	wg.Wait()
	fmt.Println("All workers cancelled")
}
