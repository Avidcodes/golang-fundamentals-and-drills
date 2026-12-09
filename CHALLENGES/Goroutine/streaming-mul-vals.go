package main

// import "fmt"

// func sender(out chan<- int) {

// 	items := []int{10, 20, 30, 40}
// 	for _, item := range items {
// 		out <- item
// 	}
// 	close(out)

// }

// func main() {

// 	out := make(chan int)

// 	go sender(out)

// 	for val := range out {
// 		fmt.Println(val)
// 	}
// }
