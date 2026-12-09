package main

// import "fmt"

// func generateNumbers(count int, ch chan int) {
// 	for i := range count {
// 		ch <- (i + 1) * 10
// 	}

// 	close(ch)
// }

// func main() {

// 	ch := make(chan int)

// 	go generateNumbers(10, ch)

// 	for val := range ch {
// 		fmt.Println(val)
// 	}

// }
