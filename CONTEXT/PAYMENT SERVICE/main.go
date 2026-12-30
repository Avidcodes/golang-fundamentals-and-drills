package main

import (
	"context"
	"fmt"
	"time"
)

type Result struct {
	Service string
	Status string
	Err error
}

func paymentService(ctx context.Context, resultsCh chan Result) (err error) {

	defer func(){
		result := Result{Service: "Payment Service", Status: "", Err: nil}

		if err == nil {
			result.Status = "Successful"
		} else {
			result.Status = "Failed"
			result.Err = err
		}

		resultsCh <- result
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(3  * time.Second):
		fmt.Println("Payment completed")
		return nil
	}

}

func main() {
	resultsCh := make(chan Result, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 2 * time.Second)
	defer cancel()

	paymentService(ctx, resultsCh)
	close(resultsCh)

	fmt.Println(<-resultsCh)


}
