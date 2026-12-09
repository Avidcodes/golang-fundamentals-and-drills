package main

// import "fmt"

// func sumSlice(in chan []int, out chan int) {
// 	total := 0

// 	values := <-in

// 	for _, val := range values {
// 		total += val
// 	}

// 	out <- total

// }

// func main() {

// 	in := make(chan []int)
// 	out := make(chan int)

// 	go sumSlice(in, out)

// 	in <- []int{5, 10, 15}

// 	output := <-out

// 	fmt.Println(output)

// }
