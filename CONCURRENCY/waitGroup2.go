package main

// import (
// 	"fmt"
// 	"strconv"
// 	"sync"
// 	"time"
// )

// func runJob(job string, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	lastChar := string(job[len(job)-1])
// 	num, err := strconv.Atoi(lastChar)
// 	if err != nil {
// 		fmt.Println("Invalid job format:", job)
// 		return
// 	}

// 	if num%2 == 0 {
// 		time.Sleep(250 * time.Millisecond)
// 	} else {
// 		time.Sleep(100 * time.Millisecond)
// 	}

// 	fmt.Println("Completed", job)
// }

// func main() {
// 	var wg sync.WaitGroup
// 	jobs := make([]string, 0, 5)

// 	for i := range 5 {
// 		jobs = append(jobs, fmt.Sprintf("JOB-%d", i+1))
// 	}

// 	for _, job := range jobs {
// 		wg.Add(1)
// 		go runJob(job, &wg)
// 	}

// 	wg.Wait()
// 	fmt.Println("Batch Finished")
// }
