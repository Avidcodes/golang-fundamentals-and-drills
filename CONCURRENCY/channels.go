package main

// import "fmt"

// func worker(id int, ch chan string) {
// 	ch <- fmt.Sprintf("Worker %d done", id)
// }

// func main() {
// 	ch := make(chan string)

// 	go worker(1, ch)
// 	go worker(2, ch)
// 	reply1 := <-ch
// 	reply2 := <-ch

// 	fmt.Println(reply1, reply2)
// }
