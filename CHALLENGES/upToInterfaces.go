package main

// import "fmt"

// type Vehicle interface {
// 	ProcessOrder() string
// }

// type DeliveryMan struct {
// 	parcelId        string
// 	driverName      string
// 	amount          float64
// 	recepientMobile string
// 	contactAddress  string
// 	delivered       bool
// }

// type CargoTruck struct {
// 	cargoId       string
// 	origin        string
// 	destination   string
// 	clearingPrice float64
// 	delivered     bool
// }

// func (d DeliveryMan) ProcessOrder() string {
// 	if d.delivered {
// 		return "Parcel " + d.parcelId + " was delivered successfully."
// 	}
// 	return "Parcel " + d.parcelId + " was returned."
// }

// func (c CargoTruck) ProcessOrder() string {
// 	if c.delivered {
// 		return "Cargo " + c.cargoId + " was delivered successfully."
// 	}
// 	return "Cargo " + c.cargoId + " was returned."
// }

// func main() {
// 	order1 := DeliveryMan{
// 		parcelId:        "1738AZH",
// 		driverName:      "Mr. Adamu Isaac",
// 		amount:          145.42,
// 		recepientMobile: "+234 708 306 7972",
// 		contactAddress:  "Victory Estate, Ajah, Lagos State, Nigeria",
// 		delivered:       true,
// 	}
// 	order2 := DeliveryMan{
// 		parcelId:        "0292FMK",
// 		driverName:      "Mr. Clement Okafor",
// 		amount:          201.09,
// 		recepientMobile: "+234 801 239 7455",
// 		contactAddress:  "Block B, Abayomi Hostel, Itamerin, Ogun State, Nigeria",
// 		delivered:       false,
// 	}

// 	cargo1 := CargoTruck{
// 		cargoId:       "#2821UD",
// 		origin:        "Shenghen Port, China",
// 		destination:   "Chicago, United States of America",
// 		clearingPrice: 291928.90,
// 		delivered:     false,
// 	}
// 	cargo2 := CargoTruck{
// 		cargoId:       "#2719HG",
// 		origin:        "Atlantic Ports, New Zealand",
// 		destination:   "Christ Church, Austria",
// 		clearingPrice: 57451.38,
// 		delivered:     true,
// 	}

// 	veh := []Vehicle{order1, cargo2, order2, cargo1}

// 	for _, order := range veh {
// 		fmt.Println(order.ProcessOrder())
// 	}
// }
