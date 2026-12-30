package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

type Service struct {
	Type    string
	Work func(context.Context, context.Context) error
	Timeout time.Duration
}

type Result struct {
	Type string
	Status string
	Err error
	Reason string
}

func processPayment(ctx context.Context, timeout context.Context) error {
	id := "1292 92020 9223"
	bal := 58790.21
	amt := 20000.00

	select {
	case <-ctx.Done():
		return errors.New("context cancellation")
	case <-timeout.Done():
		return errors.New("timed out")
	default:
		if len(id) 	!= 15 {
			return errors.New("invalid card number")
		}

		if amt <= 0 {
			return errors.New("Invalid amount")
		}

		if bal < amt {
			return errors.New("insufficient funds")
		}
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timeout.Done():
		return errors.New("timed out")
	case <-time.After(3 * time.Second):
		return nil
	}

}

func verifyUser(ctx context.Context, timeout context.Context) error {
	type UserDetails struct {
		Email string
		PhoneNumber string
		Age int
		Country string
	}

	user := UserDetails{Email: "user@gmail.com", PhoneNumber: "07083067972", Age: 19, Country: "Nigeria"}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timeout.Done():
		return errors.New("timed out")
	default:
		if strings.TrimSpace(user.Email) == "" {
			return errors.New("email cannot be empty")
		}

		if len(strings.TrimSpace(user.Email)) <= 5 {
			return errors.New("email is invalid")
		}

		if strings.TrimSpace(user.PhoneNumber) == "" {
			return errors.New("phone number cannot be empty")
		}

		if len(strings.TrimSpace(user.PhoneNumber)) != 11 && strings.ToLower(strings.TrimSpace(user.Country)) == "nigeria" {
			return errors.New("Invalid phone number for specified country")
		}

		if user.Age <= 0 {
			return errors.New("Invalid age")
		}

		if user.Age < 18 {
			return errors.New("Age requirement not met")
		}
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timeout.Done():
		return errors.New("timed out")
	case <-time.After(4 * time.Second):
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			return nil
		}
	}
}

func deliverNotification(ctx context.Context, timeout context.Context) error {
	type NotificationInfo struct {
		ContactInformation bool
		Channel string
	}

	message := "Dear {userName}, Your transfer of {amt} to {receipientName} has been completed. If you haven't initiated this transaction, kindly reach out to customer service or dial *#*#123 to secure your account"

	userPref := NotificationInfo{ContactInformation: true, Channel: "sms"}

	sms := func (ctx context.Context) error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-timeout.Done():
				return errors.New("timed out")
			case <-time.After(3 * time.Second):
				return nil
			}
	}

	email := func (ctx context.Context) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timeout.Done():
			return errors.New("timed out")
		case <-time.After(5 * time.Second):
			return nil
		}
	}

	select {
	case <- ctx.Done():
		return ctx.Err()
	case <-timeout.Done():
		return errors.New("timed out")
	default:
		if !userPref.ContactInformation {
			return errors.New("contact information missing")
		}

		if len(strings.TrimSpace(message)) < 1 {
			return errors.New("Message field is empty")
		}

		switch userPref.Channel {
		case "sms":
			err := sms(ctx)
			if err != nil {
				return err
			}
		case "email":
			err := email(ctx)
			if err != nil {
				return err
			}
		default:
			return errors.New("invalid notification channel")
		}

	return nil
	}
}

func worker(ctx context.Context, service Service, resultCh chan<- Result) (err error, reason string) {
	timeout, cancelTimeout := context.WithTimeout(ctx, service.Timeout)
	defer cancelTimeout()

	defer func() {
		result := Result{Type: service.Type}

		if err != nil {
			result.Status = "Failed"
			result.Err = err
			result.Reason = reason
		} else {
			result.Status = "Successful"
			result.Reason = "Completed"
		}
		resultCh <- result
	}()

	select {
	case <-ctx.Done():
		err = ctx.Err()
		reason = "Deadline Exceeded"
		return err, reason
	default:
		err = service.Work(ctx, timeout)
		if err != nil {
			switch {
			case errors.Is(err, context.DeadlineExceeded):
				reason = "Deadline Exceeded"
			case errors.Is(err, context.Canceled):
				reason = "Context Cancelled"
			case err.Error() == "timed out":
				reason = "Service Timed Out"
			default:
				reason = "Something Went Wrong"
			}
			return err, reason
		}

		reason = "Completed"
		return nil, reason
	}
}

func main() {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(6 * time.Second))
	defer cancel()
	services := []Service{
		{Type: "Payment Processing", Work: processPayment, Timeout: 2 * time.Second},
		{Type: "User Verification", Work: verifyUser, Timeout: 2 * time.Second},
		{Type: "Notification Delivery", Work: deliverNotification, Timeout: 2 * time.Second},
	}
	var wg sync.WaitGroup
	var secWg sync.WaitGroup
	resultCh := make(chan Result)

	secWg.Go(func() {
		for result := range resultCh {
			fmt.Println(result)
		}
	})

	for _, service := range services {
		wg.Go(func() {worker(ctx, service, resultCh)})
	}

	wg.Wait()
	close(resultCh)
	secWg.Wait()

	fmt.Println("Program Finished")

}
