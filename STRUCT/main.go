package main

import "fmt"

type Person struct {
	name       string
	age        int
	level      int
	department string
}

func main() {

	p1 := Person{name: "Adetunji Tomiwa", level: 200, age: 18, department: "Computer Science"}

	fmt.Println(p1)

}