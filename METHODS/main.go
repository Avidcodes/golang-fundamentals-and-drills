package main

import (
	"fmt"
	"strconv"
)

type Person struct {
	name string
	age  int
}

func (the Person) greetPerson() string {
	return "Congratulations," + the.name + ", You have emerged as the best graduating student at age " + strconv.Itoa(the.age) + "."
}

func main() {

	bestGrad := Person{name: "Adetunji Tomiwa Shoaga", age: 20}

	fmt.Println(bestGrad.greetPerson())

}