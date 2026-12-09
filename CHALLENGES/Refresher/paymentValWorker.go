package main

// import "fmt"

// type PaymentRequest struct {
// 	ID     string
// 	Amount float64
// }

// type PaymentResult struct {
// 	ID       string
// 	Approved bool
// 	Reason   string
// }

// func validatePayment(in <-chan PaymentRequest, out chan<- PaymentResult) {

// 	inReq := <-in

// 	if inReq.Amount > 0 && inReq.Amount <= 50000 {
// 		out <- PaymentResult{ID: inReq.ID, Approved: true, Reason: "Payment approved"}
// 		return
// 	}

// 	out <- PaymentResult{ID: inReq.ID, Approved: false, Reason: "Invalid Amount"}
// }

// func main() {

// 	in := make(chan PaymentRequest)
// 	out := make(chan PaymentResult)

// 	go validatePayment(in, out)

// 	in <- PaymentRequest{ID: "1234AB", Amount: 0000}

// 	res := <-out

// 	fmt.Printf("Transaction Result: \nID: %s\nApproved: %t\nReason: %s\n", res.ID, res.Approved, res.Reason)

// }
