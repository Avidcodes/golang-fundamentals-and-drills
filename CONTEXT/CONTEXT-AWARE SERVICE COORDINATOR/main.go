package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

type Service struct {
	Name string
	ProcessingTime <-chan time.Time
	Timeout time.Duration
}

type Result struct {
	Service string
	Status string
	Err error
	Reason string
}

func processService(ctx context.Context, service Service, resultCh chan<- Result) (err error, str string) {

	timeout, cancelTimeout := context.WithTimeout(ctx, service.Timeout)
	defer cancelTimeout()

	defer func() {
		result := Result{Service: service.Name, Status: "", Err: nil}

		if err != nil {
			result.Status = "Failed"
			result.Err = err
			switch str {
			case "Timeout":
				result.Reason = "Service Timed Out"
			case "Deadline":
				result.Reason = "Deadline Exceeded"
			}
		} else {
			result.Status = "Successful"
		}
		resultCh <- result
	}()

	select {
	case <-ctx.Done():
		return ctx.Err(), "Program Timeout"
	case <-timeout.Done():
		if ctx.Err() != nil {
			return ctx.Err(), "Program Timeout"
		} else {
			return ctx.Err(), "Deadline Exceeded"
		}
	case <-service.ProcessingTime:
		return nil, ""
	}

}

func main() {
	var wg sync.WaitGroup
	var secWg sync.WaitGroup
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(5 * time.Second))
	defer cancel()
	resultCh := make(chan Result)

	services := []Service{
		{Name: "Payment", ProcessingTime: time.After(2 * time.Second), Timeout: 3 * time.Second},
		{Name: "User", ProcessingTime: time.After(4 * time.Second), Timeout: 3 * time.Second},
		{Name: "Notification", ProcessingTime: time.After(1 * time.Second), Timeout: 3 * time.Second},
	}

	secWg.Go(func() {
		for res := range resultCh {
			if res.Status != "Successful" {
			fmt.Printf("%s SERVICE RESULTS\nSTATUS: %s\nERROR: %v\nREASON: %s\n\n ", strings.ToUpper(res.Service),res.Status, res.Err, res.Reason)
			} else {
			fmt.Printf("%s SERVICE RESULTS\nSTATUS: %s\n\n", strings.ToUpper(res.Service),res.Status)
			}
		}
	})

	for i := range 3{
		wg.Go(func() {processService(ctx, services[i], resultCh)})
	}

	wg.Wait()
	close(resultCh)

	secWg.Wait()

	fmt.Println("All process completed")
}
