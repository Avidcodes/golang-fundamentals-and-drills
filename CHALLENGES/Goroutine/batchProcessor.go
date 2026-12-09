package main

// import (
// 	"fmt"
// 	"sync"
// 	"time"
// )

// type Transaction struct {
// 	ID     int
// 	Amount float64
// 	Status string
// }

// func processBatch(batchID int, txns []Transaction, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	settled := 0
// 	flagged := 0

// 	if batchID != 1 && batchID != 2 {
// 		fmt.Println("Error, Batch Not Found")
// 		return
// 	} else {
// 		for _, transaction := range txns {
// 			time.Sleep(500 * time.Millisecond)
// 			if transaction.Amount <= 5000.00 {
// 				transaction.Status = "SETTLED"
// 				settled++
// 			} else {
// 				transaction.Status = "FLAGGED"
// 				flagged++
// 			}
// 			fmt.Printf("ID: %d, Amount: %.2f, Status: %s\n", transaction.ID, transaction.Amount, transaction.Status)
// 		}
// 		fmt.Printf("BATCH SUMMARY: \n BatchID: %d\nSettled: %d\nFlagged: %d\n", batchID, settled, flagged)
// 	}

// }

// func main() {

// 	var wg sync.WaitGroup
// 	allTransaction := []Transaction{}

// 	for i := range 6 {
// 		allTransaction = append(allTransaction, Transaction{ID: i + 1, Amount: float64((i + 1) * 2400.00), Status: "PENDING"})
// 	}

// 	wg.Add(2)
// 	go processBatch(1, allTransaction[:3], &wg)
// 	go processBatch(2, allTransaction[3:], &wg)

// 	wg.Wait()
// 	fmt.Println("All batches processed")
// }
