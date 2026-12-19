package main

import (
	"fmt"
	"time"
)

func main() {
	cacheCh := make(chan string)
	dbCh := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		cacheCh <- "Cache Hit"
	}()

	go func() {
		time.Sleep(300 * time.Millisecond)
		dbCh <- "DB Hit"
	}()

	for range 2 {
		select {
		case res := <-cacheCh:
			fmt.Println(res)
		case res := <-dbCh:
			fmt.Println(res)
		}
	}
}
