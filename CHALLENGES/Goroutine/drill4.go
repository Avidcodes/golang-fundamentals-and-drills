package main

// import "fmt"

// type Query struct {
// 	Key    string
// 	Target int
// }

// type Response struct {
// 	Found, TargetMet, TargetSurpassed bool
// }

// func worker(in <-chan Query, out chan<- Response) {

// 	allStaffs := map[string]int{"Ade": 178, "Testimony": 120, "Bayo": 93, "Tomiwa": 32, "Vincent": 34, "Wunmi": 210}
// 	queryInput := <-in

// 	val, ok := allStaffs[queryInput.Key]

// 	if !ok {
// 		out <- Response{Found: false, TargetMet: false, TargetSurpassed: false}
// 		return
// 	}

// 	if val < queryInput.Target {
// 		out <- Response{Found: true, TargetMet: false, TargetSurpassed: false}
// 		return
// 	}

// 	if val == queryInput.Target {
// 		out <- Response{Found: true, TargetMet: true, TargetSurpassed: false}
// 	}

// 	out <- Response{Found: true, TargetMet: true, TargetSurpassed: true}

// }

// func main() {

// 	in := make(chan Query)
// 	out := make(chan Response)

// 	go worker(in, out)

// 	in <- Query{Key: "Toma", Target: 100}

// 	output := <-out

// 	if !output.Found {
// 		fmt.Println("Worker not in company's database")
// 		return
// 	}

// 	if output.TargetMet {
// 		if !output.TargetSurpassed {
// 			fmt.Println("Worker Exist and Target was met on the dot")
// 			return
// 		}
// 		fmt.Println("Worker Exist but Target was not met")
// 		return
// 	}

// 	if output.TargetMet && output.TargetSurpassed {
// 		fmt.Println("Worker Exist and Target met, Promotion Recommended")
// 		return
// 	}

// }
