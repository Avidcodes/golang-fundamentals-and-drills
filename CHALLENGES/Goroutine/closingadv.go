package main

import "fmt"

func producer(in chan<- string) {
	names := []string{"Ade", "Bayo", "Tunde", "Kate", "Lanre"}

	for _, name := range names {
		in <- name
	}
	close(in)
}

func transformer(in <-chan string, out chan<- string) {
	for name := range in {
		out <- "Hello, " + name
	}
	close(out)
}

func main() {

	in := make(chan string)
	out := make(chan string)

	go producer(in)
	go transformer(in, out)

	for val := range out {
		fmt.Println(val)
	}

}
