package main

import "fmt"

func sendWithCancel(items []string, done <-chan struct{}) <-chan string {

	out := make(chan string)

	go func() {
		for _, item := range items {
			select {
			case out <- item:
				return
			case <-done:
				return
			}
		}
		close(out)
	}()

	return out
}

func main() {

	done := make(chan struct{})

	count := 0

	res := sendWithCancel([]string{"Ade", "Tunji", "Mat", "Tom"}, done)

	for val := range res {
		if count == 2 {
			close(done)
			return
		} else {
			fmt.Println(val)
			count++
		}
	}

}
