package main

// import (
// 	"fmt"
// 	"strconv"
// 	"sync"
// 	"time"
// )

// type Task struct {
// 	ID          int
// 	Title       string
// 	Attempts    int
// 	MaxAttempts int
// }

// func executeTask(task Task, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	for task.MaxAttempts > task.Attempts {
// 		task.Attempts++
// 		time.Sleep(80 * time.Millisecond)
// 		fmt.Printf("%s, Current Attempt: %d, Max Attempts %d\n", task.Title, task.Attempts, task.MaxAttempts)
// 	}
// 	fmt.Printf("Task with Title: %s, completed!\n", task.Title)

// }

// func main() {

// 	var wg sync.WaitGroup

// 	taskCount := 4

// 	allTasks := []Task{}

// 	for i := range taskCount {
// 		taskID := i + 1
// 		titleFormt := "TASK-" + strconv.Itoa(taskID)

// 		if taskID == 2 {
// 			allTasks = append(allTasks, Task{ID: taskID, Title: titleFormt, Attempts: 0, MaxAttempts: 3})
// 		} else {
// 			allTasks = append(allTasks, Task{ID: taskID, Title: titleFormt, Attempts: 0, MaxAttempts: 1})
// 		}
// 	}

// 	for _, task := range allTasks {
// 		wg.Add(1)
// 		go executeTask(task, &wg)
// 	}

// 	wg.Wait()
// 	fmt.Println("All Tasks completed")
// }
