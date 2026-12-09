package main

import "fmt"

type Car struct {
	owner    string
	make     string
	year     int
	model    string
	licensed bool
}

func (c Car) transferOwnership(newOwner string) {
	c.owner = newOwner 
	fmt.Println("New Owner: " + c.owner)
}

func (c Car) toggleVehicleLicense() {
	c.licensed = !c.licensed
	if (!c.licensed) {
		fmt.Println("licensing Disbanded")
	} else {fmt.Println("Licensing Approved")}
}

func main() {

	c1 := Car{owner: "Mr. Adetunji Tomiwa Shoaga", make: "Lamborghini", year: 2026, model: "Urus", licensed: true}
	c1.transferOwnership("Mr. Adetunji Michael")
	c1.toggleVehicleLicense()
	fmt.Println(c1)

}