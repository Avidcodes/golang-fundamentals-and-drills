package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Account struct {
	Name     string
	Balance  float64
	isActive bool
}

type Payment struct {
	PaymentID string
	Sender    Account
	Receiver  Account
	Amount    float64
}

type PaymentResult struct {
	PaymentID                         string
	Completed                         bool
	Cancelled_And_Refunded            bool
	Cancelled_And_Need_Reconciliation bool
	Failed                            bool
	Recorded bool
}

type TransferResult struct {
	completed bool
	debited_notCredited bool
	recorded bool
}

type TransactionHistory struct {
	PaymentId 						string
	Sender 							Account
	Receiver 						Account
	Amount 							float64
	Status 							TransferResult
}

func validatePayment(ctx context.Context, sender Account, receiver Account) (bool, bool) {
	select {
		case <-ctx.Done():
			return true, false
		default:
			if !(sender.isActive && receiver.isActive) {
				return false, false
			}
	}
	return false, true
}

func checkBalance(ctx context.Context, sender Account, payment Payment) (bool, bool) {
	select {
	case <-ctx.Done():
		return true, false
	default:
		if sender.Balance < payment.Amount {
			return false, false
		}
	}
	return false, true
}

func transferFunds(ctx context.Context, sender *Account, receiver *Account, payment Payment) TransferResult {
	var wg sync.WaitGroup
	var secWg sync.WaitGroup
	select {
	case <-ctx.Done():
		return TransferResult{completed: false, debited_notCredited: false, recorded: false}
	default:
		select {
		case <-ctx.Done():
			return TransferResult{completed: false, debited_notCredited: false, recorded: false}
		default:
			wg.Go(func() {sender.Balance -= payment.Amount})
		}

		wg.Wait()

		select {
		case <-ctx.Done():
			return TransferResult{completed: true, debited_notCredited: true, recorded: false}
		default:
			secWg.Go(func() {receiver.Balance += payment.Amount})
		}

		secWg.Wait()

		return TransferResult{completed: true, debited_notCredited: false, recorded: false}
	}
}


func processPayment(ctx context.Context, payment Payment, paymentResults chan<- PaymentResult) {
	validateCancelled, bothActive := validatePayment(ctx, payment.Sender, payment.Receiver)
	if validateCancelled {
		paymentResults <- PaymentResult{PaymentID: payment.PaymentID, Completed: false, Cancelled_And_Refunded: false, Cancelled_And_Need_Reconciliation: false, Failed: true, Recorded: false}
		return
	} else if !bothActive {
		paymentResults <- PaymentResult{PaymentID: payment.PaymentID, Completed: false, Cancelled_And_Refunded: false, Cancelled_And_Need_Reconciliation: false, Failed: true, Recorded: false}
		return
	} else {
		balanceCheckCancelled, check := checkBalance(ctx, payment.Sender, payment)
		if balanceCheckCancelled {
			paymentResults <- PaymentResult{PaymentID: payment.PaymentID, Completed: false, Cancelled_And_Refunded: false, Cancelled_And_Need_Reconciliation: false, Failed: true, Recorded: false}
			return
		} else if !balanceCheckCancelled && !check {
			paymentResults <- PaymentResult{PaymentID: payment.PaymentID, Completed: false, Cancelled_And_Refunded: false, Cancelled_And_Need_Reconciliation: false, Failed: true, Recorded: false}
			return
		} else {
			result := transferFunds(ctx, &payment.Sender, &payment.Receiver, payment)

			if !result.completed {
				paymentResults <- PaymentResult{PaymentID: payment.PaymentID, Completed: false, Cancelled_And_Refunded: false, Cancelled_And_Need_Reconciliation: false, Failed: true, Recorded: false}
			} else if result.debited_notCredited {
				paymentResults <- PaymentResult{PaymentID: payment.PaymentID, Completed: false, Cancelled_And_Refunded: false, Cancelled_And_Need_Reconciliation: true, Failed: true, Recorded: false}
			} else {
				paymentResults <- PaymentResult{PaymentID: payment.PaymentID, Completed: true, Cancelled_And_Refunded: false, Cancelled_And_Need_Reconciliation: false, Failed: false, Recorded: true}
			}
		}
	}

}

func worker(ctx context.Context, paymentCh chan Payment, paymentResults chan PaymentResult) {
	for {
		select {
			case <-ctx.Done():
				return
			case payment, ok := <-paymentCh:
				if !ok {
					return
				}
				processPayment(ctx, payment, paymentResults)
	}

}
}

func main() {

	payments := []Payment{
		{
			PaymentID: "PAY-001",
			Sender:    Account{Name: "Tomiwa", Balance: 150000.00, isActive: true},
			Receiver:  Account{Name: "Ada", Balance: 42000.00, isActive: true},
			Amount:    12500.00,
		},
		{
			PaymentID: "PAY-002",
			Sender:    Account{Name: "Ada", Balance: 42000.00, isActive: true},
			Receiver:  Account{Name: "Tunde", Balance: 88500.50, isActive: true},
			Amount:    7300.50,
		},
		{
			PaymentID: "PAY-003",
			Sender:    Account{Name: "Tunde", Balance: 88500.50, isActive: true},
			Receiver:  Account{Name: "Zainab", Balance: 19200.00, isActive: true},
			Amount:    5400.00,
		},
		{
			PaymentID: "PAY-004",
			Sender:    Account{Name: "Zainab", Balance: 19200.00, isActive: false},
			Receiver:  Account{Name: "Chidi", Balance: 64000.00, isActive: true},
			Amount:    25000.00,
		},
		{
			PaymentID: "PAY-005",
			Sender:    Account{Name: "Chidi", Balance: 64000.00, isActive: true},
			Receiver:  Account{Name: "Kemi", Balance: 10500.00, isActive: true},
			Amount:    9800.00,
		},
		{
			PaymentID: "PAY-006",
			Sender:    Account{Name: "Kemi", Balance: 10500.00, isActive: true},
			Receiver:  Account{Name: "Bola", Balance: 31000.00, isActive: false},
			Amount:    15000.00,
		},
		{
			PaymentID: "PAY-007",
			Sender:    Account{Name: "Bola", Balance: 31000.00, isActive: true},
			Receiver:  Account{Name: "Femi", Balance: 53200.75, isActive: true},
			Amount:    4150.75,
		},
		{
			PaymentID: "PAY-008",
			Sender:    Account{Name: "Femi", Balance: 53200.75, isActive: true},
			Receiver:  Account{Name: "Ngozi", Balance: 77400.00, isActive: true},
			Amount:    18900.00,
		},
		{
			PaymentID: "PAY-009",
			Sender:    Account{Name: "Ngozi", Balance: 77400.00, isActive: true},
			Receiver:  Account{Name: "Seyi", Balance: 2700.00, isActive: true},
			Amount:    6250.00,
		},
		{
			PaymentID: "PAY-010",
			Sender:    Account{Name: "Seyi", Balance: 2700.00, isActive: true},
			Receiver:  Account{Name: "Tomiwa", Balance: 137500.00, isActive: true},
			Amount:    3100.00,
		},
	}
	paymentCh := make(chan Payment)
	ctx, cancel := context.WithTimeout(context.Background(), 320 * time.Millisecond)
	defer cancel()
	paymentResults := make(chan PaymentResult)
	var wg sync.WaitGroup
	var secWg sync.WaitGroup
	var prWg sync.WaitGroup

	wg.Go(func() {worker(ctx, paymentCh, paymentResults)})

	secWg.Go(func() {
		for paymentResult := range paymentResults {
			if paymentResult.Completed {
				fmt.Printf("Transaction Successful\nPayment Id: %s\n\n", paymentResult.PaymentID)
			} else if paymentResult.Cancelled_And_Refunded {
				fmt.Printf("Transaction Declined, Money Reversed\nPayment Id: %s\n\n", paymentResult.PaymentID)
			} else if paymentResult.Cancelled_And_Need_Reconciliation {
				fmt.Printf("Sender Debited and needs Reconciliation\nPayment Id: %s\n\n", paymentResult.PaymentID)
			} else if paymentResult.Failed {
				fmt.Printf("Transaction Failed\nPayment Id: %s\n\n", paymentResult.PaymentID)
			}
		}
	})


	prWg.Go(func(){for _, payment := range payments {
		defer close(paymentCh)
		select {
		case <-ctx.Done():
			return
		case paymentCh <- payment:
		}
	}
})

	go func() {
		wg.Wait()
		prWg.Wait()
		close(paymentResults)
	}()

	secWg.Wait()

	select {
	case <-ctx.Done():
		fmt.Printf("Time out")

	default:
		fmt.Println("All transaction processed")
	}
}
