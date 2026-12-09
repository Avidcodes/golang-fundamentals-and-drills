package main

// import (
// 	"errors"
// 	"fmt"
// )

// func ProcessWithdrawal(balance float64, amount float64, isAccountActive bool) (float64, error) {
// 	if !isAccountActive {
// 		return 0, errors.New("Account is Suspended")
// 	} else if amount <= 0 {
// 		return 0, fmt.Errorf("Invalid Amount %.2f: Amount must be greater than zero", amount)
// 	} else if amount > balance {
// 		return 0, fmt.Errorf("Insufficient funds: Available: %.2f, Requested: %.2f", balance, amount)
// 	}

// 	newBalance := balance - amount

// 	return newBalance, nil
// }

// func main() {
// 	acctBal, err := ProcessWithdrawal(10000, 829.25, true)

// 	if err != nil {
// 		fmt.Println(err)
// 	} else {
// 		fmt.Println("Withdrawal Completed")
// 		fmt.Println("New Balance: ", acctBal)
// 	}
// }
