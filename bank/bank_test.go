package bank

import "testing"

func TestTransactionsAndValidation(t *testing.T) {
	a := NewBankAccount("1", "Test", 100)
	if err := a.Deposit(0); err == nil {
		t.Fatal("expected zero deposit error")
	}
	if err := a.Withdraw(101); err == nil {
		t.Fatal("expected insufficient funds error")
	}
	if len(a.Transactions) != 0 {
		t.Fatal("failed operations must not be recorded")
	}
	if err := a.Deposit(50); err != nil {
		t.Fatal(err)
	}
	if err := a.Withdraw(25); err != nil {
		t.Fatal(err)
	}
	if a.GetBalance() != 125 {
		t.Fatalf("balance = %v, want 125", a.GetBalance())
	}
	if len(a.Transactions) != 2 {
		t.Fatalf("transactions = %d, want 2", len(a.Transactions))
	}
}
