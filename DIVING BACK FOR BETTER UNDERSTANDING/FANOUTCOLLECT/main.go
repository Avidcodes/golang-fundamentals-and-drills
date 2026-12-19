package main

import (
	"fmt"
)

func fanOutCollect(tasks []func() string) []string {

	allOutputs := []string{}

	out := make(chan string, len(tasks))

	if len(tasks) == 0 {
		fmt.Println("Empty Tasks")
		return allOutputs
	}

	for _, fn := range tasks {
		go func(task func() string) {
			out <- task()
		}(fn)
	}

	for range len(tasks) {
		allOutputs = append(allOutputs, <-out)
	}

	return allOutputs
}

func func1() string {
	return "Hello"
}
func func2() string {
	return "World"
}
func func3() string {
	return "Catfish"
}

func main() {

	tasks := []func() string{func1, func2, func3}

	outputs := fanOutCollect(tasks)

	for _, output := range outputs {
		fmt.Println(output)
	}

}
