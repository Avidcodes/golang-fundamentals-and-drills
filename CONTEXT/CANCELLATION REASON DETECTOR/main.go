package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {

	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(context.Background(), 300 * time.Second)
	defer cancel()
	wg.Go(func() {
		<-ctx.Done()
		val := ctx.Err()

		if val == context.Canceled {
			fmt.Println("Operation Cancelled manually")
		} else {
			fmt.Println("Operation timed out")
		}
	})

	select {
	case <-time.After(1 * time.Second):
		cancel()
	case <-ctx.Done():
	}

	wg.Wait()

}
