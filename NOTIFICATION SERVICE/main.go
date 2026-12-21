package main

import (
	"fmt"
	"time"
)

func worker(provider string, receipt chan<- struct{}, lat time.Duration, fail bool) {

	defer func() {
		receipt <- struct{}{}
	}()

	if fail {
		fmt.Printf("Process Failed for Provider %s\n", provider)
		return
	}

	time.Sleep(lat)
	fmt.Printf("Worker Completed, Provider %s\n", provider)

}

func coordinator(receipt <-chan struct{}, done chan struct{}, n int) {
	defer close(done) 
	for range n {
		<-receipt
	}

}

func main() {
	ch := make(chan struct{}, 4)
	done := make(chan struct{})

	go worker("Email", ch, 120*time.Millisecond, false)
	go worker("SMS", ch, 120*time.Millisecond, true)
	go worker("Push", ch, 120*time.Millisecond, false)
	go worker("Webhook", ch, 120*time.Millisecond, false)

	go coordinator(ch, done, 4)

	<-done
	fmt.Println("All done")

}
