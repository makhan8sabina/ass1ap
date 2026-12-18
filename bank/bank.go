package bank

import (
	"bufio"
	"errors"
	"fmt"
	"os"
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
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	a.Balance += amount
	a.transactions = append(a.transactions, fmt.Sprintf("deposit %.2f", amount))
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	if amount > a.Balance {
		return errors.New("insufficient funds")
	}
	a.Balance -= amount
	a.transactions = append(a.transactions, fmt.Sprintf("withdraw %.2f", amount))
	return nil
}

func (a *BankAccount) GetBalance() float64 { return a.Balance }

func (a *BankAccount) PrintHistory() {
	if len(a.transactions) == 0 {
		fmt.Println("No transactions.")
		return
	}
	for i, t := range a.transactions {
		fmt.Printf("%d. %s\n", i+1, t)
	}
}

func readAmount(reader *bufio.Reader) (float64, error) {
	fmt.Print("Amount: ")
	line, _ := reader.ReadString('\n')
	return strconv.ParseFloat(strings.TrimSpace(line), 64)
}

func RunBank() {
	acc := &BankAccount{AccountNumber: "KZ001", HolderName: "Student"}
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("=== Bank ===")
		fmt.Println("1. Deposit 2. Withdraw 3. Balance 4. History 0. Back")
		fmt.Print("> ")
		line, err := reader.ReadString('\n')
		if err != nil && line == "" {
			return
		}
		switch strings.TrimSpace(line) {
		case "1", "2":
			amount, perr := readAmount(reader)
			if perr != nil {
				fmt.Println("Error: invalid number")
				continue
			}
			var opErr error
			if strings.TrimSpace(line) == "1" {
				opErr = acc.Deposit(amount)
			} else {
				opErr = acc.Withdraw(amount)
			}
			if opErr != nil {
				fmt.Println("Error:", opErr)
			} else {
				fmt.Println("Done.")
			}
		case "3":
			fmt.Printf("Balance: %.2f\n", acc.GetBalance())
		case "4":
			acc.PrintHistory()
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
