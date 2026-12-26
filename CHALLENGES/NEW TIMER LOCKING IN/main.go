package main

import (
	"fmt"
	"time"
)

type Service struct {
	User string
	Name string
	Lat  time.Duration
}

func processService(user string, name string, lat time.Duration, ch chan<- string) {
	time.Sleep(lat)
	ch <- fmt.Sprintf("%s:%s\n", name, user)
}

func main() {

	allServices := []Service{
		{User: "user-42", Name: "replica-a", Lat: 120 * time.Millisecond},
		{User: "user-42", Name: "replica-b", Lat: 450 * time.Millisecond},
	}
	res := make(chan string, len(allServices))
	timeout := 600 * time.Millisecond
	timer := time.NewTimer(timeout)

	defer timer.Stop()

	for _, service := range allServices {
		go processService(service.User, service.Name, service.Lat, res)
	}

	select {
	case val := <-res:
		fmt.Println(val)
	case <-timer.C:
		fmt.Println("timed out")
	}

}
