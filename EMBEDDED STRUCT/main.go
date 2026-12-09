package main

import (
	"fmt"
)

type Person struct {
	name string
	age int
	favSport []Sport
}

type Sport struct {
	name string
	position string
}

func main() {
	p1 := Person{name: "Adetunji", age: 20, favSport: []Sport{{name: "Avid", position: "DM"}, {name: "Tunde", position: "CM"}}}

	fmt.Println(len(p1.favSport))
}