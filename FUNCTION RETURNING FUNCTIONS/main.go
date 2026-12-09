package main

import "fmt"

func getFunc(firstName string) func(string) string {
	return func(secondName string) string {
		return firstName + " " + secondName
	}
}

func main() {

	

	firstFunc := getFunc("Adetunji")
	fullName := firstFunc("Tomiwa")

	fmt.Println(fullName)
}