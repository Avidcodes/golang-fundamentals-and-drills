package main

// import (
// 	"errors"
// 	"time"
// )

// type Task struct {
// 	ID       int
// 	Payload  string
// 	Duration time.Duration
// }

// type TaskResult struct {
// 	TaskID int
// 	Output string
// 	Err    error
// }

// func RunBatch(tasks []Task, workerCount int, deadline time.Duration) []TaskResult {

// 	jobs := make(chan Task)
// 	results := make(chan TaskResult)

// 	for range workerCount {
// 		go func() {
// 			for task := range jobs {
// 				if task.Payload == "" {
// 					results <- TaskResult{TaskID: task.ID, Output: task.Payload, Err: errors.New("empty payload")}
// 					return
// 				}
// 				time.Sleep(task.Duration)
// 				results <- TaskResult{TaskID: task.ID, Output: "Processed " + task.Payload, Err: nil}
// 			}
// 		}()
// 	}

// 	allTasks := []TaskResult{}

// 	for res := range results {
// 		allTasks = append(allTasks, res)
// 	}
// 	close(jobs)
// 	return allTasks

// }

// func main() {

// }
