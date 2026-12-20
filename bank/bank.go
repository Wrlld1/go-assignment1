package bank

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []string
}

func (a *BankAccount) Deposit(amount float64) error {
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return errors.New("amount must be a finite number")
	}
	if amount <= 0 {
		return errors.New("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.transactions = append(a.transactions, fmt.Sprintf("Deposit: %.2f", amount))
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return errors.New("amount must be a finite number")
	}
	if amount <= 0 {
		return errors.New("withdraw amount must be greater than 0")
	}
	if amount > a.Balance {
		return errors.New("not enough money on the account")
	}
	a.Balance -= amount
	a.transactions = append(a.transactions, fmt.Sprintf("Withdraw: %.2f", amount))
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func readLine(scanner *bufio.Scanner, text string) string {
	fmt.Print(text)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func Run(scanner *bufio.Scanner) {
	account := BankAccount{AccountNumber: "KZ001", HolderName: "Student"}

	for {
		fmt.Println("=== Bank ===")
		fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. History 0. Back")
		choice := readLine(scanner, "> ")

		if choice == "1" {
			text := readLine(scanner, "Amount: ")
			amount, err := strconv.ParseFloat(text, 64)
			if err != nil {
				fmt.Println("Error: please enter a number")
				continue
			}
			err = account.Deposit(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit done.")
			}
		} else if choice == "2" {
			text := readLine(scanner, "Amount: ")
			amount, err := strconv.ParseFloat(text, 64)
			if err != nil {
				fmt.Println("Error: please enter a number")
				continue
			}
			err = account.Withdraw(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdraw done.")
			}
		} else if choice == "3" {
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		} else if choice == "4" {
			if len(account.transactions) == 0 {
				fmt.Println("No transactions yet")
			}
			for i, t := range account.transactions {
				fmt.Printf("%d. %s\n", i+1, t)
			}
		} else if choice == "0" {
			return
		} else {
			fmt.Println("Wrong choice")
		}
	}
}
