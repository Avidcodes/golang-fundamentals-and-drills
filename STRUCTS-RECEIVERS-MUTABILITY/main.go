package main

import "fmt"

type Account struct {
	Owner   string
	Balance int
}

func (a *Account) Deposit(amount int) bool {
	if amount <= 0 {
		return false
	}

	a.Balance += amount

	return true
}

func (a Account) Summary() string {
	return fmt.Sprintf("%s: %d", a.Owner, a.Balance)
}

func main() {

	accounts := []Account{{Owner: "Ada", Balance: 100}, {Owner: "Tola", Balance: 200}}

	snapshot := accounts[0]

	accounts[0].Deposit(50)
	accounts[0].Deposit(-20)

	fmt.Println(accounts[0].Summary())
	fmt.Println(snapshot.Summary())
	fmt.Println(accounts[1].Summary())

}
