package main

// import "fmt"

// type Response struct {
// 	value     int
// 	completed bool
// }

// func worker(key string, in chan map[string]int, out chan Response) {

// 	mp := <-in

// 	val, ok := mp[key]

// 	if !ok {
// 		out <- Response{value: 0, completed: false}
// 		return
// 	}

// 	out <- Response{value: val, completed: true}
// }

// func main() {

// 	in := make(chan map[string]int)
// 	out := make(chan Response)

// 	go worker("Dapo", in, out)

// 	in <- map[string]int{"Ade": 75, "Bayo": 54, "Cole": 90, "Dapo": 0}

// 	result := <-out

// 	if !result.completed {
// 		fmt.Println("Key not found")
// 		return
// 	}
// 	fmt.Printf("Key Found\nResult: %d", result.value)

// }
