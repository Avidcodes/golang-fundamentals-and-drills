package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func worker(workerId int, ctx context.Context) {
	<-ctx.Done()
	fmt.Printf("Worker Id: %d\n", workerId)
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var wg sync.WaitGroup

	for i:=1;i<5;i++{
		wg.Go(func() {worker(i, ctx)})
	}

	go func(){
		<-time.After(2 * time.Second)
		cancel()
	}()

	wg.Wait()
	fmt.Println("All workers exited")
}
