package bank

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Transaction struct {
	Type   string
	Amount float64
}
type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func NewBankAccount(number, holder string, openingBalance float64) *BankAccount {
	return &BankAccount{AccountNumber: number, HolderName: holder, Balance: openingBalance, Transactions: make([]Transaction, 0)}
}
func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Deposit", Amount: amount})
	return nil
}
func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds")
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Withdrawal", Amount: amount})
	return nil
}
func (a *BankAccount) GetBalance() float64 { return a.Balance }

func Run(in *bufio.Scanner, out io.Writer) {
	account := NewBankAccount("KZ001", "Student", 1000)
	for {
		fmt.Fprintln(out, "\n=== Bank ===")
		fmt.Fprintln(out, "1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		fmt.Fprint(out, "Choose: ")
		if !in.Scan() {
			return
		}
		switch strings.TrimSpace(in.Text()) {
		case "1":
			amount, ok := readAmount(in, out)
			if !ok {
				continue
			}
			if err := account.Deposit(amount); err != nil {
				fmt.Fprintln(out, "Error:", err)
			} else {
				fmt.Fprintln(out, "Deposit successful.")
			}
		case "2":
			amount, ok := readAmount(in, out)
			if !ok {
				continue
			}
			if err := account.Withdraw(amount); err != nil {
				fmt.Fprintln(out, "Error:", err)
			} else {
				fmt.Fprintln(out, "Withdrawal successful.")
			}
		case "3":
			fmt.Fprintf(out, "Account: %s | Holder: %s | Balance: %.2f\n", account.AccountNumber, account.HolderName, account.GetBalance())
		case "4":
			if len(account.Transactions) == 0 {
				fmt.Fprintln(out, "No transactions.")
			}
			for i, t := range account.Transactions {
				fmt.Fprintf(out, "%d. %s: %.2f\n", i+1, t.Type, t.Amount)
			}
		case "0":
			return
		default:
			fmt.Fprintln(out, "Invalid choice.")
		}
	}
}
func readAmount(in *bufio.Scanner, out io.Writer) (float64, bool) {
	fmt.Fprint(out, "Amount: ")
	if !in.Scan() {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(in.Text()), 64)
	if err != nil {
		fmt.Fprintln(out, "Error: enter a valid number.")
		return 0, false
	}
	return v, true
}
