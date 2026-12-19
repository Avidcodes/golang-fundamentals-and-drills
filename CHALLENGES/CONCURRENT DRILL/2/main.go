package main

import "fmt"

func sendItems(items []string) <-chan string {

	out := make(chan string)

	go func() {
		for _, item := range items {
			out <- item
		}
		close(out)
	}()

	return out
}

func main() {

	output := sendItems([]string{"Ade", "Tunji", "Tom", "Matthew"})

	for out := range output {
		fmt.Println(out)
	}
}
