package main

// import (
// 	"fmt"
// 	"sync"
// 	"time"
// )

// func processOrder(s string, wg *sync.WaitGroup) {
// 	defer wg.Done()
// 	time.Sleep(150 * time.Millisecond)
// 	fmt.Println("Order", s, "processed successfully!")
// }

// func main() {
// 	var wg sync.WaitGroup

// 	orders := []string{"ORD-101", "ORD-102", "ORD-103", "ORD-104", "ORD-105"}

// 	wg.Add(len(orders))

// 	for _, order := range orders {
// 		go processOrder(order, &wg)
// 	}

// 	wg.Wait()
// 	fmt.Println("All orders ready for dispatch!")
// }
