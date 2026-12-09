package main

// import (
// 	"fmt"
// 	"sync"
// 	"time"
// )

// type Job struct {
// 	ID        int
// 	Endpoint  string
// 	LatencyMs int
// }

// func processJob(job Job, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	fmt.Printf("Job started. ID: %d, Endpoint: %s, LatencyMs: %d\n", job.ID, job.Endpoint, job.LatencyMs)
// 	time.Sleep(time.Duration(job.LatencyMs) * time.Millisecond)
// 	fmt.Printf("Job ended. ID: %d, Endpoint: %s, LatencyMs: %d\n", job.ID, job.Endpoint, job.LatencyMs)
// }

// func main() {
// 	var wg sync.WaitGroup

// 	endPoints_Lat := map[string]int{
// 		"/auth/login":         120,
// 		"/payments/charge":    50,
// 		"/orders/create":      200,
// 		"/notifications/send": 80}

// 	allJobs := []Job{}

// 	count := 1

// 	for enp, lat := range endPoints_Lat {
// 		jobId := count
// 		allJobs = append(allJobs, Job{ID: jobId, Endpoint: enp, LatencyMs: lat})
// 		count++
// 	}

// 	for _, job := range allJobs {
// 		wg.Add(1)
// 		go processJob(job, &wg)
// 	}
// 	wg.Wait()
// 	fmt.Println("All endpoints checked")

// }
