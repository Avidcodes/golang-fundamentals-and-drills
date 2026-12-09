package main

import "fmt"

type Transactor interface {
	Summary() string
	TransferTo(to *BankAccount, amount int) bool
}

type BankAccount struct {
	acctNo  string
	Owner   string
	Balance int
}

func deposit(acc *BankAccount, amount int) bool {
	if acc == nil || amount <= 0 {
		return false
	}

	acc.Balance += amount
	return true
}

func (acc *BankAccount) withdraw(amount int) bool {
	if acc == nil || amount <= 0 {
		return false
	}

	if acc.Balance < amount {
		fmt.Println("Insufficient Balance")
		return false
	}

	acc.Balance -= amount
	return true
}

func (acc BankAccount) Summary() string {
	res := fmt.Sprintf("Account Number: %s. Account Name: %s. Account Balance: %d", acc.acctNo, acc.Owner, acc.Balance)
	return res
}

func (acc *BankAccount) TransferTo(to *BankAccount, amount int) bool {
	if acc == nil || to == nil {
		return false
	}

	if acc.acctNo == to.acctNo {
		fmt.Println("Invalid Transfer: type: TRANSFER_TO_SELF")
		return false
	}

	if amount <= 0 {
		fmt.Println("Invalid Amount")
		return false
	}

	if acc.Balance < amount {
		fmt.Println("Insufficient Funds")
		return false
	}

	if amount > 0 {
		withdrawRes := acc.withdraw(amount)

		if withdrawRes {
			depositRes := deposit(to, amount)

			if !depositRes {
				deposit(acc, amount)
				fmt.Println("Failed Transaction!")
				return false
			}
			return true
		}
		return false
	}

	return false
}

func ProcessPayment(from Transactor, to *BankAccount, amount int) {
	fmt.Println(from.Summary())

	if amount > 0 {
		res := from.TransferTo(to, amount)

		if res {
			fmt.Println("Processed Successfully")
		}

		fmt.Println("An error occussed")
	}

}

func main() {

	acct1 := BankAccount{acctNo: "1233211", Owner: "Tunde", Balance: 5000}
	acct2 := BankAccount{acctNo: "1233261", Owner: "Sayo", Balance: 2000}

	ProcessPayment(&acct1, &acct2, 500)

}
