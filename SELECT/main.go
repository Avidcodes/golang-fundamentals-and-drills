package main

import (
	"fmt"
	"time"
)

func fetchProfile(profileCh chan string) {
	time.Sleep(400 * time.Millisecond)
	profileCh <- "User: Avid"

}

func main() {

	profileCh := make(chan string)

	go fetchProfile(profileCh)

	select {
	case res := <-profileCh:
		fmt.Println(res)
	case <-time.After(250 * time.Millisecond):
		fmt.Println("Request timed out")
	}
}
