package main

import (
	"fmt"
	"sync"
)

func worker(i int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Worker %d done\n", i)
}

func main() {

	n := 3
	var wg sync.WaitGroup

	for i := range n {
		wg.Add(1)
		go worker((i + 1), &wg)
	}

	wg.Wait()

	fmt.Println("All done")

}
