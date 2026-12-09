package main

import "fmt"

type PowerSource interface {
	RunningHours() float64
}

type BackupPower interface {
	RunningHours() float64
	canSurvBlackout(hours float64) string
}

type Generator struct {
	Name     string
	CurrFuel float64
	BurnRate float64
}

type Inverter struct {
	Name     string
	ChargeWh float64
	LoadW    float64
}

func (g Generator) RunningHours() float64 {
	return g.CurrFuel / g.BurnRate
}

func (i Inverter) RunningHours() float64 {
	return i.ChargeWh / i.LoadW
}

func (g Generator) canSurvBlackout(hours float64) string {
	fuelNeeded := g.BurnRate * hours

	if g.CurrFuel >= fuelNeeded {
		return "The Generator survived the Blackout"
	}

	return fmt.Sprintf("The %s died early after %.1f hours", g.Name, g.RunningHours())
}

func (i Inverter) canSurvBlackout(hours float64) string {
	powerNeeded := i.LoadW * hours

	if i.ChargeWh >= powerNeeded {
		return "The Inverter survived the Blackout"
	}

	return fmt.Sprintf("The %s died early after %.1f hours", i.Name, i.RunningHours())
}
 
func CheckPower(b BackupPower, hours float64) {
	fmt.Println(b.canSurvBlackout(hours))
}

func main() {

	gen1 := Generator{Name: "Mikano", CurrFuel: 500, BurnRate: 50}

	fmt.Println(gen1.canSurvBlackout(17))
}
