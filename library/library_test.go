package library

import "testing"

func TestBookLifecycleAndErrors(t *testing.T) {
	l := NewLibrary()
	b := Book{ID: "B1", Title: "Go", Author: "Author"}
	if err := l.AddBook(b); err != nil {
		t.Fatalf("AddBook: %v", err)
	}
	if err := l.AddBook(b); err == nil {
		t.Fatal("expected duplicate ID error")
	}
	if err := l.BorrowBook("missing"); err == nil {
		t.Fatal("expected missing book error")
	}
	if err := l.BorrowBook("B1"); err != nil {
		t.Fatalf("BorrowBook: %v", err)
	}
	if got := len(l.ListAvailableBooks()); got != 0 {
		t.Fatalf("available books = %d, want 0", got)
	}
	if err := l.BorrowBook("B1"); err == nil {
		t.Fatal("expected already borrowed error")
	}
	if err := l.ReturnBook("B1"); err != nil {
		t.Fatalf("ReturnBook: %v", err)
	}
	if err := l.ReturnBook("B1"); err == nil {
		t.Fatal("expected not borrowed error")
	}
	if got := len(l.ListAvailableBooks()); got != 1 {
		t.Fatalf("available books = %d, want 1", got)
	}
}
