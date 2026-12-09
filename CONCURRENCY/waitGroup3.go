package main

// import (
// 	"fmt"
// 	"strconv"
// 	"sync"
// 	"time"
// )

// type Job struct {
// 	ID       int
// 	Name     string
// 	Duration time.Duration
// }

// func runJob(job Job, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	if job.Duration <= 0 {
// 		err := fmt.Errorf("An Error Occurred with %s", job.Name)
// 		fmt.Println(err)
// 		return
// 	} else {
// 		time.Sleep(job.Duration)
// 		fmt.Println("Completed, ", job.Name, job.Duration)
// 	}

// }

// func main() {

// 	var wg sync.WaitGroup

// 	jobCount := 6

// 	jobs := []Job{}
// 	for job := range jobCount {
// 		mainJobNo := job + 1
// 		jobName := "JOB-" + strconv.Itoa(mainJobNo)

// 		if mainJobNo == 4 {
// 			jobs = append(jobs, Job{ID: mainJobNo, Name: jobName, Duration: 0})
// 		} else if mainJobNo%2 == 0 {
// 			jobs = append(jobs, Job{ID: mainJobNo, Name: jobName, Duration: 250 * time.Millisecond})
// 		} else {
// 			jobs = append(jobs, Job{ID: mainJobNo, Name: jobName, Duration: 100 * time.Millisecond})
// 		}
// 	}

// 	for _, job := range jobs {
// 		wg.Add(1)
// 		go runJob(job, &wg)
// 	}

// 	wg.Wait()
// 	fmt.Println("Batch Finished")
// }
