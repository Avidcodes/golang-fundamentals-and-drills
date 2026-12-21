package main

import (
	"fmt"
	"time"
)

func processPayment(rail string, receipt chan<- struct{}, lat time.Duration, Isactive bool) {
	defer func() {
		receipt <- struct{}{}
	}()

	if !Isactive {
		fmt.Printf("Payment Error, Inactive Rail Type: %s\n", rail)
		return
	}

	time.Sleep(lat)
	fmt.Printf("Payment successful, Rail: %s\n", rail)
}

func coordinator(receipts <-chan struct{}, done chan<- struct{}, n int) {

	defer func() {
		close(done)
	}()

	for range n {
		<-receipts
	}
}

func main() {

	receipt := make(chan struct{}, 3)
	done := make(chan struct{})

	go processPayment("Card", receipt, 150*time.Millisecond, true)
	go processPayment("Bank_Transfer", receipt, 300*time.Millisecond, false)
	go processPayment("Wallet", receipt, 400*time.Millisecond, true)

	go coordinator(receipt, done, 3)

	<-done
	fmt.Println("Checkout finished")

}
